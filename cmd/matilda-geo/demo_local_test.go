//go:build !democontainer

package main

import "testing"

func TestLocalDemoAddress(t *testing.T) {
	opts, err := parseOptions([]string{"-demo"}, storeEnv(""))
	if err != nil {
		t.Fatal(err)
	}
	if !opts.demo || opts.listenAddress() != "127.0.0.1:8080" {
		t.Fatalf("unexpected demo listener: %s", opts.listenAddress())
	}
}
