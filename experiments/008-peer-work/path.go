package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"strings"
	"sync"
	"time"
)

type delivery struct {
	Sent, Arrived     int64
	Payload, Received string
	Reused            bool
	Protocol          string
}
type link struct {
	log    delivery
	server *httptest.Server
	rx, tx *net.UDPConn
	mu     sync.Mutex
	origin time.Time
}

func (l *link) close() {
	if l.server != nil {
		l.server.Close()
	}
	if l.tx != nil {
		l.tx.Close()
	}
	if l.rx != nil {
		l.rx.Close()
	}
}
func (l *link) accept(s string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.log.Received = s
	l.log.Arrived = since(l.origin)
}
func (l *link) poll(start time.Time) (string, int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.log.Received, since(start)
}
func timely(at, poll int64) bool { return at > 0 && at <= poll }
func connect(mode string) (*link, error) {
	l := new(link)
	switch mode {
	case "none":
		return l, nil
	case "h2":
		s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == "POST" {
				b, err := io.ReadAll(r.Body)
				if err != nil {
					w.WriteHeader(400)
					return
				}
				l.accept(string(b))
			}
			w.WriteHeader(204)
		}))
		s.EnableHTTP2 = true
		s.StartTLS()
		l.server = s
		s.Client().Timeout = 3 * time.Second
		res, err := s.Client().Get(s.URL)
		if err != nil {
			s.Close()
			return nil, err
		}
		res.Body.Close()
		if res.ProtoMajor != 2 {
			s.Close()
			return nil, fmt.Errorf("no h2")
		}
	case "udp":
		rx, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			return nil, err
		}
		l.rx = rx
		l.tx, err = net.DialUDP("udp4", nil, rx.LocalAddr().(*net.UDPAddr))
		if err != nil {
			l.close()
			return nil, err
		}
		if _, err = l.tx.Write([]byte("warm")); err == nil {
			err = rx.SetReadDeadline(time.Now().Add(time.Second))
			if err == nil {
				_, err = rx.Read(make([]byte, 4))
			}
		}
		if err != nil {
			l.close()
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unknown path")
	}
	return l, nil
}
func (l *link) send(start time.Time, payload string) error {
	l.log.Payload = payload
	l.mu.Lock()
	l.origin = start
	l.mu.Unlock()
	if l.server != nil {
		req, err := http.NewRequest("POST", l.server.URL, strings.NewReader(payload))
		if err != nil {
			return err
		}
		trace := &httptrace.ClientTrace{GotConn: func(info httptrace.GotConnInfo) { l.log.Reused = info.Reused }}
		req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))
		l.log.Sent = since(start)
		res, err := l.server.Client().Do(req)
		if err != nil {
			return err
		}
		res.Body.Close()
		l.log.Protocol = res.Proto
		if res.ProtoMajor != 2 || res.StatusCode != 204 || !l.log.Reused {
			return fmt.Errorf("expected reused HTTP/2")
		}
		return nil
	}
	l.log.Protocol = "UDP"
	b := []byte(payload)
	if err := l.rx.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		return err
	}
	l.log.Sent = since(start)
	if _, err := l.tx.Write(b); err != nil {
		return err
	}
	buf := make([]byte, 65535)
	n, err := l.rx.Read(buf)
	if ne, ok := err.(net.Error); ok && ne.Timeout() {
		return nil
	}
	if err != nil {
		return err
	}
	l.accept(string(buf[:n]))
	return nil
}
