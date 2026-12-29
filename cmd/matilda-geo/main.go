// Command matilda-geo publishes and serves geographic catalogues.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/haspadar/matilda-geo/internal/api"
	"github.com/haspadar/matilda-geo/internal/catalogue"
	"github.com/haspadar/matilda-geo/internal/release"
	"github.com/haspadar/matilda-geo/internal/sample"
)

func main() {
	opts, err := parseOptions(os.Args[1:], os.LookupEnv)
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		log.Print(err)
		os.Exit(2)
	}
	err = opts.execute(os.Getenv("MATILDA_GEO_TOKEN"), os.Stdout)
	if err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func (o options) execute(token string, out io.Writer) error {
	switch {
	case o.publish != "":
		version, err := release.Publish(o.store, o.publish)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, version)
		return err
	case o.activate != "":
		return release.Activate(o.store, o.activate)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if o.check {
		return o.checkSelected(ctx, token)
	}
	if o.demo {
		handler, err := api.NewDemo()
		if err != nil {
			return err
		}
		return listenAndServe(ctx, o.listenAddress(), handler, nil, nil)
	}
	var reload chan os.Signal
	if o.store != "" {
		reload = make(chan os.Signal, 1)
		signal.Notify(reload, syscall.SIGHUP)
		defer signal.Stop(reload)
	}
	live := &liveCatalogue{store: o.store}
	if err := live.load(); err != nil {
		return err
	}
	handler, err := api.NewLive(live.current.Load, token)
	if err != nil {
		return err
	}
	return listenAndServe(ctx, o.listenAddress(), handler, reload, live.load)
}

func (o options) listenAddress() string {
	if o.demo {
		return net.JoinHostPort(demoHost, strconv.Itoa(o.port))
	}
	return loopbackAddress(o.port)
}

func listenAndServe(ctx context.Context, address string, handler http.Handler, reload <-chan os.Signal, load func() error) error {
	listener, err := net.Listen("tcp4", address)
	if err != nil {
		return err
	}
	log.Printf("Listening on http://%s", listener.Addr())
	return serve(ctx, listener, handler, reload, load)
}

type liveCatalogue struct {
	store   string
	current atomic.Pointer[catalogue.Catalogue]
}

func (l *liveCatalogue) load() error {
	var data *catalogue.Catalogue
	var err error
	if l.store == "" {
		data, err = sample.Germany()
	} else {
		data, err = release.Load(l.store)
	}
	if err != nil {
		return fmt.Errorf("load catalogue: %w", err)
	}
	l.current.Store(data)
	return nil
}

func loopbackAddress(port int) string {
	return net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
}

func serve(ctx context.Context, listener net.Listener, handler http.Handler, reload <-chan os.Signal, load func() error) error {
	server := &http.Server{
		Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10,
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	for ctx.Err() == nil {
		select {
		case err := <-done:
			return err
		case <-ctx.Done():
		case <-reload:
			if err := load(); err != nil {
				log.Printf("Keeping the current catalogue: %v", err)
			}
		}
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
