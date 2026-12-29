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
	rawPort := flags.String("port", defaultPort, "IPv4 loopback port")
	flags.BoolVar(&opts.check, "check", false, "check the local catalogue and exit")
	flags.Func("publish", "publish a release from a JSON `file`", opts.adminFlag(&opts.publish))
	flags.Func("activate", "select a published `version`", opts.adminFlag(&opts.activate))
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	if flags.NArg() != 0 {
		return options{}, errors.New("unexpected positional argument")
	}
	store, configured := lookupEnv("MATILDA_GEO_STORE")
	if configured && strings.TrimSpace(store) == "" {
		return options{}, errors.New("MATILDA_GEO_STORE cannot be empty")
	}
	opts.store = store
	if opts.publish != "" || opts.activate != "" {
		if opts.check {
			return options{}, errors.New("cannot combine -check with -publish or -activate")
		}
		if !configured {
			return options{}, errors.New("-publish and -activate require MATILDA_GEO_STORE")
		}
		return opts, nil
	}
	port, err := strconv.ParseUint(*rawPort, 10, 16)
	if err != nil || port == 0 {
		return options{}, errors.New("MATILDA_GEO_PORT or -port must be a decimal port from 1 to 65535")
	}
	opts.port = int(port)
	return opts, nil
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
