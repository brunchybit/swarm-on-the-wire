// Experiment 003 compares complete loopback delivery paths with identical framing.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

const frameSize = 96

func frame(u Update) []byte {
	b, err := json.Marshal(u)
	check(err)
	if len(b) >= frameSize {
		panic("update exceeds experiment frame")
	}
	for len(b) < frameSize-1 {
		b = append(b, ' ')
	}
	return append(b, '\n')
}

// Count outbound writes below TLS. The initial handshakes are subtracted
// once all streams are open. TCP/IP and link-layer headers are outside Go.
type byteConn struct {
	net.Conn
	total *atomic.Int64
}

func (c byteConn) Write(b []byte) (int, error) {
	n, err := c.Conn.Write(b)
	c.total.Add(int64(n))
	return n, err
}

type byteListener struct {
	net.Listener
	total *atomic.Int64
}

func (l byteListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return byteConn{c, l.total}, nil
}

type receiver func(int, []byte)
type path struct {
	send  func(int, []byte)
	close func()
}

func streamReader(i int, body io.ReadCloser, receive receiver, wg *sync.WaitGroup) {
	defer wg.Done()
	defer body.Close()
	reader := bufio.NewReader(body)
	for {
		b, err := reader.ReadBytes('\n')
		if err == io.EOF && len(b) == 0 {
			return
		}
		check(err)
		receive(i, b)
	}
}

func h2Path(receive receiver, total *atomic.Int64) path {
	var streams [4]chan []byte
	var wg sync.WaitGroup
	for i := range streams {
		streams[i] = make(chan []byte)
	}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		i, err := strconv.Atoi(req.URL.Path[1:])
		if err != nil || i < 0 || i >= len(streams) {
			http.NotFound(w, req)
			return
		}
		flush := w.(http.Flusher)
		flush.Flush()
		for b := range streams[i] {
			_, err := w.Write(b)
			check(err)
			flush.Flush()
		}
	}))
	server.Listener = byteListener{server.Listener, total}
	server.EnableHTTP2 = true
	server.StartTLS()
	for i := range streams {
		r, err := server.Client().Get(server.URL + "/" + strconv.Itoa(i))
		check(err)
		if r.ProtoMajor != 2 || r.StatusCode != 200 {
			panic("expected HTTP/2 stream")
		}
		wg.Add(1)
		go streamReader(i, r.Body, receive, &wg)
	}
	return path{func(i int, b []byte) { streams[i] <- b }, func() {
		for _, s := range streams {
			close(s)
		}
		wg.Wait()
		server.Close()
	}}
}

func tcpPath(receive receiver, total *atomic.Int64) path {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	check(err)
	defer l.Close()
	var writers [4]byteConn
	var wg sync.WaitGroup
	for i := range writers {
		c, err := net.Dial("tcp4", l.Addr().String())
		check(err)
		peer, err := l.Accept()
		check(err)
		writers[i] = byteConn{peer, total}
		wg.Add(1)
		go streamReader(i, c, receive, &wg)
	}
	return path{func(i int, b []byte) { _, err := writers[i].Write(b); check(err) }, func() {
		for _, w := range writers {
			w.Close()
		}
		wg.Wait()
	}}
}

func udpPath(receive receiver, total *atomic.Int64) path {
	listen := func() *net.UDPConn {
		c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		check(err)
		return c
	}
	sender := listen()
	src := sender.LocalAddr().(*net.UDPAddr).AddrPort()
	var peers [4]*net.UDPConn
	var wg sync.WaitGroup
	for i := range peers {
		c := listen()
		peers[i] = c
		wg.Add(1)
		go func() {
			defer wg.Done()
			var b [frameSize + 1]byte
			for {
				n, from, err := c.ReadFromUDPAddrPort(b[:])
				if errors.Is(err, net.ErrClosed) {
					return
				}
				check(err)
				if from == src {
					receive(i, b[:n])
				}
			}
		}()
	}
	return path{func(i int, b []byte) {
		n, err := sender.WriteToUDP(b, peers[i].LocalAddr().(*net.UDPAddr))
		check(err)
		total.Add(int64(n))
	}, func() {
		for _, p := range peers {
			p.Close()
		}
		wg.Wait()
		sender.Close()
	}}
}

type observation struct {
	Result
	Rep, Every, Expected, Workers, DelayNS, GOMAXPROCS, SocketBytes int
	CPUNS                                                           int64
	LatencyNS                                                       []int64
}

func measure(jobs [][]block, mode string, seed int64, every, rep int) observation {
	// At most one improvement per round, one message per worker and version.
	// Keep timing metadata out of the payload and out of the pruning decision.
	var sent [4][49]atomic.Int64
	var written atomic.Int64
	clock := time.Now()
	samples := make(chan int64, 4*48)
	inbox := make([]chan Update, 4)
	for i := range inbox {
		inbox[i] = make(chan Update, 48)
	}
	receive := func(i int, b []byte) {
		if len(b) != frameSize {
			panic("invalid message size")
		}
		var u Update
		check(json.Unmarshal(b, &u))
		end := time.Since(clock).Nanoseconds()
		start := sent[i][u.Version].Load()
		if u.Task != seed || start == 0 || end < start {
			panic("invalid delivery")
		}
		inbox[i] <- u
		samples <- end - start
	}
	var p path
	switch mode {
	case "h2":
		p = h2Path(receive, &written)
	case "tcp":
		p = tcpPath(receive, &written)
	case "udp":
		p = udpPath(receive, &written)
	default:
		panic("unknown path")
	}
	link := wire{inbox: inbox, send: func(i int, u Update) {
		sent[i][u.Version].Store(time.Since(clock).Nanoseconds())
		p.send(i, frame(u))
	}}
	r := observation{Rep: rep, Every: every, Expected: oracle(jobs), Workers: 4, DelayNS: 1000000, GOMAXPROCS: runtime.GOMAXPROCS(0)}
	base := written.Load()
	cpu := cpuNS()
	r.Result = search(jobs, mode, seed, time.Millisecond, 0, every, link)
	r.CPUNS = cpuNS() - cpu
	timer := time.NewTimer(100 * time.Millisecond)
	defer timer.Stop()
drain:
	for len(r.LatencyNS) < r.Sent {
		select {
		case n := <-samples:
			r.LatencyNS = append(r.LatencyNS, n)
		case <-timer.C:
			break drain
		}
	}
	r.SocketBytes = int(written.Load() - base)
	p.close()
	return r
}

func runTransport(rep int) {
	order := rand.New(rand.NewSource(int64(3003 + rep)))
	enc := json.NewEncoder(os.Stdout)
	for seed := int64(3001); seed <= 3020; seed++ {
		jobs := workload(seed, 4, false)
		type condition struct {
			mode  string
			every int
		}
		var plan []condition
		for _, k := range []int{1, 2, 3, 5, 10, 20} {
			for _, mode := range []string{"h2", "tcp", "udp"} {
				plan = append(plan, condition{mode, k})
			}
		}
		order.Shuffle(len(plan), func(i, j int) { plan[i], plan[j] = plan[j], plan[i] })
		for _, c := range plan {
			r := measure(jobs, c.mode, seed, c.every, rep)
			check(enc.Encode(r))
			if r.Answer != r.Expected || len(r.LatencyNS) == 0 || r.Generated != r.Replaced+r.Pending+r.Sent || r.Received > len(r.LatencyNS) || r.Applied > r.Received {
				os.Exit(1)
			}
		}
	}
}
