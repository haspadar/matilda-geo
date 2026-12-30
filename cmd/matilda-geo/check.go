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
	"github.com/haspadar/matilda-geo/internal/release"
)

func (o options) checkSelected(ctx context.Context, token string) error {
	version := catalogue.Version
	if o.store != "" {
		// The server has already validated the manifest with this digest.
		selected, err := release.VerifySelected(o.store)
		if err != nil {
			return fmt.Errorf("verify catalogue: %w", err)
		}
		version = selected
	}
	return o.checkCatalogue(ctx, token, version)
}

func (o options) checkRequest(ctx context.Context, token string) (*http.Request, error) {
	if !o.demo && token == "" {
		return nil, errors.New("missing bearer token")
	}
	endpoint := url.URL{Scheme: "http", Host: loopbackAddress(o.port), Path: "/v1/countries"}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, err
	}
	if !o.demo {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req, nil
}

func (o options) checkCatalogue(ctx context.Context, token, version string) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := o.checkRequest(ctx, token)
	if err != nil {
		return err
	}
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
		Version string               `json:"version"`
		Items   []catalogue.Location `json:"items"`
	}
	if json.Unmarshal(body, &page) != nil || page.Version != version || len(page.Items) == 0 || page.Items[0].ID == "" {
		return errors.New("invalid country list")
	}
	return nil
}
