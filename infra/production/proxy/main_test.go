package main

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDestination(t *testing.T) {
	for _, c := range []struct {
		method, dest string
		status       int
	}{
		{"CONNECT", "api.openai.com:443", 502},
		{"CONNECT", "api.openai.com:80", 403},
		{"CONNECT", "example.org:443", 403},
		{"CONNECT", "api.openai.com.example.org:443", 403},
		{"GET", "/healthz", 204},
		{"GET", "https://api.openai.com/", 403},
	} {
		called := false
		p := tunnel{dial: func(ctx context.Context, n, a string) (net.Conn, error) {
			if n != "tcp4" || a != destination {
				t.Fatal("unexpected target")
			}
			called = true
			return nil, errors.New("offline")
		}, slots: make(chan struct{}, 1)}
		req := httptest.NewRequest(c.method, c.dest, nil)
		w := httptest.NewRecorder()
		p.ServeHTTP(w, req)
		if w.Code != c.status || called != (c.status == 502) {
			t.Fatalf("%v: %d dial=%v", c, w.Code, called)
		}
	}
}

// The first bytes after CONNECT may already be buffered by net/http.
func TestTunnelRelaysBufferedBytes(t *testing.T) {
	up, peer := net.Pipe()
	defer peer.Close()
	server := httptest.NewServer(&tunnel{
		dial:  func(context.Context, string, string) (net.Conn, error) { return up, nil },
		slots: make(chan struct{}, 1),
	})
	defer server.Close()
	client, err := net.DialTimeout("tcp", server.Listener.Addr().String(), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	deadline := time.Now().Add(4 * time.Second)
	if err := client.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	if err := peer.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(client, "CONNECT api.openai.com:443 HTTP/1.1\r\nHost: api.openai.com:443\r\n\r\nfirst"); err != nil {
		t.Fatal(err)
	}
	r := bufio.NewReader(client)
	resp, err := http.ReadResponse(r, &http.Request{Method: http.MethodConnect})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatal(resp.Status)
	}
	b := make([]byte, 5)
	if _, err := io.ReadFull(peer, b); err != nil || string(b) != "first" {
		t.Fatalf("request %q: %v", b, err)
	}
	if _, err := io.WriteString(peer, "reply"); err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadFull(r, b); err != nil || string(b) != "reply" {
		t.Fatalf("response %q: %v", b, err)
	}
}
