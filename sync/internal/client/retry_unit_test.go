/*
 * Copyright (C) 2026 Nethesis S.r.l.
 * http://www.nethesis.it - info@nethesis.it
 *
 * SPDX-License-Identifier: AGPL-3.0-or-later
 */

package client

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// newTestClient returns a client with a valid token, so no token request is made.
func newTestClient(url string) *LogtoClient {
	c := NewLogtoClient(url, "id", "secret")
	c.accessToken = "token"
	c.tokenExpiry = time.Now().Add(time.Hour)
	return c
}

func TestMakeRequestRetriesTransientGet(t *testing.T) {
	retryDelay = time.Millisecond
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) < 3 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	resp, err := newTestClient(srv.URL).makeRequest(http.MethodGet, "/api/users", nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || calls.Load() != 3 {
		t.Fatalf("status %d after %d calls, want 200 after 3", resp.StatusCode, calls.Load())
	}
}

func TestMakeRequestDoesNotRetry(t *testing.T) {
	retryDelay = time.Millisecond
	cases := []struct {
		name   string
		method string
		status int
	}{
		{"POST is not repeated", http.MethodPost, http.StatusBadGateway},
		{"client error is final", http.MethodGet, http.StatusNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				w.WriteHeader(tc.status)
			}))
			defer srv.Close()

			resp, err := newTestClient(srv.URL).makeRequest(tc.method, "/api/users", nil)
			if err != nil {
				t.Fatal(err)
			}
			_ = resp.Body.Close()
			if calls.Load() != 1 {
				t.Fatalf("%d calls, want 1", calls.Load())
			}
		})
	}
}
