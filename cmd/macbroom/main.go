// MacBroom — disk-cleanup app for macOS with a web UI.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	root "macbroom"
	"macbroom/internal/server"
)

func main() {
	var (
		addr      = flag.String("addr", "127.0.0.1:7327", "listen address (host:port)")
		noBrowser = flag.Bool("no-browser", false, "don't auto-open the browser")
	)
	flag.Parse()

	server.FrontendFS = root.Frontend

	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		// port busy; try ephemeral
		listener, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			log.Fatalf("listen: %v", err)
		}
	}
	url := "http://" + listener.Addr().String()

	srv := &http.Server{Handler: server.New()}

	go func() {
		if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Fatalf("serve: %v", err)
		}
	}()

	fmt.Println("┌─────────────────────────────────────────────┐")
	fmt.Printf("│  MacBroom is running at %-19s │\n", url)
	fmt.Println("│  Press Ctrl-C to stop                       │")
	fmt.Println("└─────────────────────────────────────────────┘")

	if !*noBrowser && runtime.GOOS == "darwin" {
		_ = exec.Command("open", url).Start()
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	select {
	case <-stop:
	case <-server.QuitChan:
		fmt.Println("Quit requested from web UI.")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	fmt.Println("\nGoodbye.")
}
