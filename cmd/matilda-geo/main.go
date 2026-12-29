// Command matilda-geo serves the embedded demonstration catalogue on loopback.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/haspadar/matilda-geo/internal/api"
	"github.com/haspadar/matilda-geo/internal/sample"
)

func main() {
	port, check, err := parseOptions(os.Args[1:], os.LookupEnv)
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		log.Print(err)
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	action := run
	if check {
		action = checkCatalogue
	}
	err = action(ctx, port, os.Getenv("MATILDA_GEO_TOKEN"))
	stop()
	if err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func parseOptions(args []string, lookupEnv func(string) (string, bool)) (int, bool, error) {
	defaultPort, ok := lookupEnv("MATILDA_GEO_PORT")
	if !ok {
		defaultPort = "8080"
	}
	flags := flag.NewFlagSet("matilda-geo", flag.ContinueOnError)
	rawPort := flags.String("port", defaultPort, "IPv4 loopback port")
	check := flags.Bool("check", false, "check the local catalogue and exit")
	if err := flags.Parse(args); err != nil {
		return 0, false, err
	}
	port, err := strconv.ParseUint(*rawPort, 10, 16)
	if err != nil || port == 0 {
		return 0, false, errors.New("MATILDA_GEO_PORT or -port must be a decimal port from 1 to 65535")
	}
	return int(port), *check, nil
}

func loopbackAddress(port int) string {
	return net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
}

func run(ctx context.Context, port int, token string) error {
	data, err := sample.Germany()
	if err != nil {
		return fmt.Errorf("load catalogue: %w", err)
	}
	handler, err := api.New(data, token)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp4", loopbackAddress(port))
	if err != nil {
		return err
	}
	log.Printf("Listening on http://%s", listener.Addr())
	return serve(ctx, listener, handler)
}

func serve(ctx context.Context, listener net.Listener, handler http.Handler) error {
	server := &http.Server{
		Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10,
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}
	drain, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(drain); err != nil {
		return errors.Join(err, server.Close(), <-done)
	}
	if err := <-done; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
