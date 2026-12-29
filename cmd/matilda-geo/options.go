package main

import (
	"errors"
	"flag"
	"strconv"
	"strings"
)

type options struct {
	port     int
	store    string
	demo     bool
	check    bool
	publish  string
	activate string
}

func parseOptions(args []string, lookupEnv func(string) (string, bool)) (options, error) {
	defaultPort, ok := lookupEnv("MATILDA_GEO_PORT")
	if !ok {
		defaultPort = "8080"
	}
	var opts options
	flags := flag.NewFlagSet("matilda-geo", flag.ContinueOnError)
	rawPort := flags.String("port", defaultPort, "IPv4 listening port")
	flags.BoolVar(&opts.demo, "demo", false, "serve only the embedded German sample without authentication")
	flags.BoolVar(&opts.check, "check", false, "check the local catalogue and exit")
	flags.Func("publish", "publish a release from a JSON `file`", opts.adminFlag(&opts.publish))
	flags.Func("activate", "select a published `version`", opts.adminFlag(&opts.activate))
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	if flags.NArg() != 0 {
		return options{}, errors.New("unexpected positional argument")
	}
	if err := opts.configureStore(lookupEnv); err != nil {
		return options{}, err
	}
	if opts.publish != "" || opts.activate != "" {
		return opts, nil
	}
	port, err := strconv.ParseUint(*rawPort, 10, 16)
	if err != nil || port == 0 {
		return options{}, errors.New("MATILDA_GEO_PORT or -port must be a decimal port from 1 to 65535")
	}
	opts.port = int(port)
	return opts, nil
}

func (opts *options) configureStore(lookupEnv func(string) (string, bool)) error {
	store, configured := lookupEnv("MATILDA_GEO_STORE")
	if opts.demo {
		_, hasToken := lookupEnv("MATILDA_GEO_TOKEN")
		if configured || hasToken || opts.publish != "" || opts.activate != "" {
			return errors.New("cannot combine -demo with MATILDA_GEO_STORE, MATILDA_GEO_TOKEN, -publish or -activate")
		}
		return nil
	}
	if configured && strings.TrimSpace(store) == "" {
		return errors.New("MATILDA_GEO_STORE cannot be empty")
	}
	opts.store = store
	if opts.publish == "" && opts.activate == "" {
		return nil
	}
	if opts.check {
		return errors.New("cannot combine -check with -publish or -activate")
	}
	if !configured {
		return errors.New("-publish and -activate require MATILDA_GEO_STORE")
	}
	return nil
}

func (o *options) adminFlag(target *string) func(string) error {
	return func(value string) error {
		if strings.TrimSpace(value) == "" || o.publish != "" || o.activate != "" {
			return errors.New("provide one nonempty -publish or -activate argument")
		}
		*target = value
		return nil
	}
}
