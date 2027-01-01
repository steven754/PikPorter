package main

import (
	"context"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/steven754/PikPorter/internal/app"
)

func main() {
	dataDir := flag.String("data", "./data", "data directory")
	socket := flag.String("socket", "", "unix socket for fnOS gateway")
	addr := flag.String("addr", "", "dev TCP address")
	flag.Parse()
	application, err := app.New(*dataDir)
	if err != nil {
		log.Fatalf("init: %v", err)
	}
	defer application.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	type spec struct {
		ln  net.Listener
		srv *http.Server
	}
	var specs []spec
	if *socket != "" {
		_ = os.MkdirAll(filepath.Dir(*socket), 0755)
		_ = os.Remove(*socket)
		ln, err := net.Listen("unix", *socket)
		if err != nil {
			log.Fatalf("listen unix: %v", err)
		}
		_ = os.Chmod(*socket, 0666)
		specs = append(specs, spec{ln, &http.Server{Handler: application.GatewayHandler(), ReadHeaderTimeout: 15 * time.Second}})
		log.Printf("gateway unix socket %s", *socket)
	}
	if *addr != "" {
		ln, err := net.Listen("tcp", *addr)
		if err != nil {
			log.Fatalf("listen tcp: %v", err)
		}
		specs = append(specs, spec{ln, &http.Server{Handler: application.DevHandler(), ReadHeaderTimeout: 15 * time.Second}})
		log.Printf("dev http://%s", *addr)
	}
	if len(specs) == 0 {
		log.Fatalf("no listener")
	}
	errCh := make(chan error, len(specs))
	for _, s := range specs {
		go func(s spec) { errCh <- s.srv.Serve(s.ln) }(s)
	}
	select {
	case <-ctx.Done():
		c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		for _, s := range specs {
			_ = s.srv.Shutdown(c)
		}
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("serve: %v", err)
		}
	}
}
