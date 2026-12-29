package main

import (
	"errors"
	"flag"
	"strings"
	"testing"
)

func TestPortSelection(t *testing.T) {
	for _, tc := range []struct {
		name  string
		env   map[string]string
		args  []string
		port  int
		check bool
	}{
		{"local default", nil, nil, 8080, false},
		{"empty", map[string]string{"MATILDA_GEO_PORT": ""}, nil, 0, false},
		{"service", map[string]string{"MATILDA_GEO_PORT": "1"}, nil, 1, false},
		{"probe", map[string]string{"MATILDA_GEO_PORT": "65535"}, []string{"-check"}, 65535, true},
		{"explicit override", map[string]string{"MATILDA_GEO_PORT": "9000"}, []string{"-port", "8081"}, 8081, false},
		{"zero", map[string]string{"MATILDA_GEO_PORT": "0"}, nil, 0, false},
		{"overflow", map[string]string{"MATILDA_GEO_PORT": "65536"}, []string{"-check"}, 0, false},
		{"malformed", map[string]string{"MATILDA_GEO_PORT": "80/tcp"}, nil, 0, false},
		{"invalid override", map[string]string{"MATILDA_GEO_PORT": "9000"}, []string{"-port=0"}, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			opts, err := parseOptions(tc.args, func(key string) (string, bool) {
				value, ok := tc.env[key]
				return value, ok
			})
			if (err != nil) != (tc.port == 0) || opts.port != tc.port || opts.check != tc.check {
				t.Fatalf("got port %d, check %t, error %v", opts.port, opts.check, err)
			}
		})
	}
}

func TestHelp(t *testing.T) {
	if _, err := parseOptions([]string{"-help"}, func(string) (string, bool) { return "", false }); !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("expected help, got %v", err)
	}
}

func TestReleaseOptionsRejectAmbiguousCommands(t *testing.T) {
	for _, tc := range []struct {
		name  string
		store string
		args  []string
	}{
		{"publish without a store", "", []string{"-publish", "data.json"}},
		{"activate without a store", "", []string{"-activate", "v"}},
		{"blank store", " ", nil},
		{"publish and activate", "store", []string{"-publish", "data.json", "-activate", "v"}},
		{"probe and activate", "store", []string{"-check", "-activate", "v"}},
		{"empty input", "store", []string{"-publish="}},
		{"unparsed flags", "store", []string{"data.json", "-check"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parseOptions(tc.args, storeEnv(tc.store)); err == nil {
				t.Fatal("invalid command accepted")
			}
		})
	}
}

func storeEnv(dir string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		if key == "MATILDA_GEO_STORE" && dir != "" {
			return dir, true
		}
		return "", false
	}
}

func TestDemoRejectsConfiguration(t *testing.T) {
	for _, tc := range []struct {
		name, key, value string
		args             []string
	}{
		{"store", "MATILDA_GEO_STORE", "store", nil},
		{"empty store", "MATILDA_GEO_STORE", "", nil},
		{"token", "MATILDA_GEO_TOKEN", "secret", nil},
		{"empty token on probe", "MATILDA_GEO_TOKEN", "", []string{"-check"}},
		{"publish", "", "", []string{"-publish", "data.json"}},
		{"activate", "", "", []string{"-activate", "v"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := parseOptions(append([]string{"-demo"}, tc.args...), func(key string) (string, bool) {
				if key == tc.key {
					return tc.value, true
				}
				return "", false
			})
			if err == nil || !strings.Contains(err.Error(), "cannot combine -demo") || strings.Contains(err.Error(), "secret") {
				t.Fatalf("unexpected demo validation result: %v", err)
			}
		})
	}
}

func TestProtectedAddress(t *testing.T) {
	opts, err := parseOptions(nil, storeEnv("store"))
	if err != nil {
		t.Fatal(err)
	}
	if opts.demo || opts.listenAddress() != "127.0.0.1:8080" {
		t.Fatalf("unexpected protected listener: %s", opts.listenAddress())
	}
}
