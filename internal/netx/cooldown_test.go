package netx

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestInvalidCustomProxyDoesNotConnectDirectly(t *testing.T) {
	for _, address := range []string{"", "not-a-url", "file://invalid"} {
		tr := buildTransport(Policy{ProxyMode: "custom", ProxyURL: address})
		req, _ := http.NewRequest(http.MethodGet, "https://example.test", nil)
		if _, err := tr.Proxy(req); err == nil {
			t.Fatalf("accepted invalid proxy %q", address)
		}
	}
}

func TestMediaTLSExceptionIsolatedFromExternalProviders(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	defer srv.Close()
	m := NewManager(Policy{IgnoreTLS: true, ProxyMode: "direct"})
	defer m.CloseIdle()
	resp, err := m.APIClient().Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	resp, err = m.ExternalClient().Get(srv.URL)
	if err == nil {
		resp.Body.Close()
		t.Fatal("third-party provider inherited media-server TLS exception")
	}
}

func TestRetryAfterSharedAcrossClientsAndSettings(t *testing.T) {
	for _, tc := range []struct {
		name, header string
		status       int
	}{
		{"seconds", "120", 429}, {"date", time.Now().Add(time.Minute).UTC().Format(http.TimeFormat), 503}, {"implicit", "", 429},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var hits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				w.Header().Set("Retry-After", tc.header)
				w.WriteHeader(tc.status)
			}))
			defer srv.Close()
			m := NewManager(Policy{ProxyMode: "direct"})
			defer m.CloseIdle()
			first, err := m.APIClient().Get(srv.URL + "/library")
			if err != nil {
				t.Fatal(err)
			}
			first.Body.Close()
			m.Apply(Policy{ProxyMode: "direct"})
			for _, client := range []*http.Client{m.MediaClient(), m.ExternalClient(), m.APIClient()} {
				resp, err := client.Get(srv.URL + "/other")
				if err != nil {
					t.Fatal(err)
				}
				resp.Body.Close()
				if resp.StatusCode != tc.status || resp.Header.Get("Retry-After") == "" {
					t.Fatalf("response %v", resp.Status)
				}
			}
			if hits.Load() != 1 {
				t.Fatalf("made %d upstream requests", hits.Load())
			}
			other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
			defer other.Close()
			resp, err := m.APIClient().Get(other.URL)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode != 204 {
				t.Fatal("unrelated server blocked")
			}
		})
	}
}
