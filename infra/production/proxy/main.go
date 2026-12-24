// Прокси передаёт зашифрованный поток в AmneziaWG. TLS завершают API и OpenAI.
package main

import (
	"context"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strings"
	"time"

	"github.com/amnezia-vpn/amneziawg-go/v3/conn"
	"github.com/amnezia-vpn/amneziawg-go/v3/device"
	"github.com/amnezia-vpn/amneziawg-go/v3/tun/netstack"
)

const destination = "api.openai.com:443"

type tunnel struct {
	dial  func(context.Context, string, string) (net.Conn, error)
	slots chan struct{}
}

func (p *tunnel) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && r.URL.Path == "/healthz" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodConnect || r.RequestURI != destination || r.Host != destination {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	select {
	case p.slots <- struct{}{}:
		defer func() { <-p.slots }()
	default:
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 7*time.Second)
	upstream, err := p.dial(ctx, "tcp4", destination)
	cancel()
	if err != nil {
		log.Print("tunnel dial failed")
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	defer upstream.Close()
	client, rw, err := http.NewResponseController(w).Hijack()
	if err != nil {
		return
	}
	defer client.Close()
	deadline := time.Now().Add(150 * time.Second)
	if client.SetDeadline(deadline) != nil || upstream.SetDeadline(deadline) != nil {
		return
	}
	if _, err = io.WriteString(client, "HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
		return
	}
	done := make(chan struct{}, 2)
	go func() {
		_, _ = io.Copy(upstream, rw.Reader)
		done <- struct{}{}
	}()
	go func() {
		_, _ = io.Copy(client, upstream)
		done <- struct{}{}
	}()
	<-done
	_ = client.Close()
	_ = upstream.Close()
	<-done
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "health" {
		c := http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{}}
		resp, err := c.Get("http://127.0.0.1:8888/healthz")
		if err != nil || resp.StatusCode != 204 {
			os.Exit(1)
		}
		_ = resp.Body.Close()
		return
	}
	raw, err := os.ReadFile("/run/awg")
	if err != nil {
		log.Fatal("cannot read VPN configuration")
	}
	address, config, ok := strings.Cut(string(raw), "\n")
	ip, err := netip.ParseAddr(address)
	if !ok || err != nil || !ip.Is4() {
		log.Fatal("invalid tunnel address")
	}
	dns := []netip.Addr{netip.MustParseAddr("1.1.1.1"), netip.MustParseAddr("9.9.9.9")}
	tun, stack, err := netstack.CreateNetTUN([]netip.Addr{ip}, dns, 1280)
	if err != nil {
		log.Fatal("cannot create userspace interface")
	}
	wg := device.NewDevice(tun, conn.NewDefaultBind(), device.NewLogger(device.LogLevelSilent, ""))
	if wg.IpcSet(config) != nil || wg.Up() != nil {
		log.Fatal("VPN configuration rejected")
	}
	srv := &http.Server{
		Addr:              "0.0.0.0:8888",
		Handler:           &tunnel{dial: stack.DialContext, slots: make(chan struct{}, 12)},
		ReadHeaderTimeout: 4 * time.Second,
		IdleTimeout:       10 * time.Second,
		MaxHeaderBytes:    8192,
		ErrorLog:          log.New(io.Discard, "", 0),
	}
	log.Print("ready for CONNECT to OpenAI via AmneziaWG")
	if srv.ListenAndServe() != nil {
		log.Fatal("listener stopped")
	}
}
