package main

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
)

type Update struct {
	Task          int64
	Version, Best int
	CreatedNS     int64
}

func (w *Update) accept(u Update) bool {
	if u.Task != w.Task || u.Version <= w.Version {
		return false
	}
	*w = u
	return true
}
func check(err error) {
	if err != nil {
		panic(err)
	}
}

// One observation stream per worker. Control messages stay in process.
type wire struct {
	inbox []chan Update
	send  func(int, Update)
	close func()
}

func connect(n, capacity int, udp bool) wire {
	in := make([]chan Update, n)
	for i := range in {
		in[i] = make(chan Update, capacity)
	}
	if udp {
		return datagrams(in)
	}
	out := make([]chan Update, n)
	for i := range out {
		out[i] = make(chan Update)
	}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i, err := strconv.Atoi(r.URL.Path[1:])
		if err != nil || i < 0 || i >= n {
			http.NotFound(w, r)
			return
		}
		flush := w.(http.Flusher)
		flush.Flush()
		enc := json.NewEncoder(w)
		for u := range out[i] {
			check(enc.Encode(u))
			flush.Flush()
		}
	}))
	server.EnableHTTP2 = true
	server.StartTLS()
	for i := range in {
		resp, err := server.Client().Get(server.URL + "/" + strconv.Itoa(i))
		check(err)
		if resp.ProtoMajor != 2 {
			panic("expected HTTP/2")
		}
		go func() {
			defer close(in[i])
			defer resp.Body.Close()
			d := json.NewDecoder(resp.Body)
			for {
				var u Update
				err := d.Decode(&u)
				if err == io.EOF {
					return
				}
				check(err)
				in[i] <- u
			}
		}()
	}
	return wire{in, func(i int, u Update) { out[i] <- u }, func() {
		for _, c := range out {
			close(c)
		}
		for _, ch := range in {
			for range ch {
			}
		}
		server.Close()
	}}
}
func datagrams(in []chan Update) wire {
	listen := func() *net.UDPConn {
		c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		check(err)
		return c
	}
	sender := listen()
	peers := make([]*net.UDPConn, len(in))
	for i := range peers {
		c := listen()
		peers[i] = c
		go func() {
			defer close(in[i])
			var buf [1024]byte
			for {
				n, addr, err := c.ReadFromUDP(buf[:])
				if err != nil {
					if !errors.Is(err, net.ErrClosed) {
						panic(err)
					}
					return
				}
				if addr.Port != sender.LocalAddr().(*net.UDPAddr).Port {
					continue
				}
				var u Update
				check(json.Unmarshal(buf[:n], &u))
				in[i] <- u
			}
		}()
	}
	return wire{in, func(i int, u Update) {
		data, err := json.Marshal(u)
		check(err)
		_, err = sender.WriteToUDP(append(data, '\n'), peers[i].LocalAddr().(*net.UDPAddr))
		check(err)
	}, func() {
		for _, c := range peers {
			c.Close()
		}
		sender.Close()
	}}
}
