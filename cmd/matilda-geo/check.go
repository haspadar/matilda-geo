package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/haspadar/matilda-geo/internal/catalogue"
)

func checkCatalogue(ctx context.Context, port int, token string) error {
	if token == "" {
		return errors.New("missing bearer token")
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	endpoint := url.URL{Scheme: "http", Host: loopbackAddress(port), Path: "/v1/countries"}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	// A single direct round trip keeps the credential on loopback even on redirects.
	transport := &http.Transport{DisableKeepAlives: true}
	resp, err := transport.RoundTrip(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("catalogue request failed")
	}
	const limit = 1 << 20
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	closeErr := resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("catalogue returned HTTP %d", resp.StatusCode)
	}
	if readErr != nil || closeErr != nil || len(body) > limit {
		return errors.New("cannot read catalogue response")
	}
	var page struct {
		Version string            `json:"version"`
		Items   []catalogue.Place `json:"items"`
	}
	if json.Unmarshal(body, &page) != nil || page.Version != catalogue.Version || len(page.Items) == 0 || page.Items[0].ID == "" {
		return errors.New("invalid country list")
	}
	return nil
}
