package media

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
)

func TestRememberedAPIRouteAndRejectedToken(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path != "/proxy/emby/Users/u/Views" {
			t.Errorf("unexpected route %s", r.URL.Path)
		}
		if r.Header.Get("X-Emby-Token") == "old" {
			w.WriteHeader(401)
			return
		}
		_, _ = w.Write([]byte(`{"Items":[]}`))
	}))
	defer srv.Close()
	prefix := "/emby"
	c := NewClient(nil)
	ep := Endpoint{Address: srv.URL + "/proxy", UserID: "u", APIPrefix: &prefix, AccessToken: "old"}
	for range 2 {
		if _, err := c.GetViews(t.Context(), ep); err == nil {
			t.Fatal("revoked token succeeded")
		}
	}
	resp, err := http.NewRequest(http.MethodGet, srv.URL+"/images", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Header.Set("X-Emby-Token", "old")
	imageResp, err := c.netMgr.MediaClient().Do(resp)
	if err != nil {
		t.Fatal(err)
	}
	imageResp.Body.Close()
	if hits.Load() != 1 || imageResp.StatusCode != 401 {
		t.Fatal("rejected credentials reached upstream again")
	}
	ep.AccessToken = "new"
	if _, err = c.GetViews(t.Context(), ep); err != nil || hits.Load() != 2 {
		t.Fatalf("fresh login failed: %v", err)
	}
}

func TestRejectedCallsDoNotProbeOtherRoutes(t *testing.T) {
	for _, code := range []int{401, 403, 429, 500} {
		for _, call := range []func(*Client, context.Context, string) error{
			func(c *Client, ctx context.Context, s string) error {
				_, err := c.Authenticate(ctx, s, "viewer", "pw")
				return err
			},
			func(c *Client, ctx context.Context, s string) error {
				_, err := c.AuthenticateToken(ctx, s, "token", "u")
				return err
			},
			func(c *Client, ctx context.Context, s string) error {
				_, err := c.GetViews(ctx, Endpoint{Address: s, UserID: "u", AccessToken: "token"})
				return err
			},
		} {
			var hits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1); w.WriteHeader(code) }))
			err := call(NewClient(nil), t.Context(), srv.URL)
			srv.Close()
			var status *httpStatusError
			if !errors.As(err, &status) || status.Status != code || hits.Load() != 1 {
				t.Fatalf("code=%d calls=%d err=%v", code, hits.Load(), err)
			}
		}
	}
}

func TestConcurrentReadersSharePrefixAndGuardBackupToken(t *testing.T) {
	var probes, private atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/emby/System/Info/Public" {
			probes.Add(1)
			if r.Header.Get("X-Emby-Token") != "" {
				t.Error("probe carried credentials")
			}
			_, _ = w.Write([]byte(`{"Id":"expected"}`))
			return
		}
		private.Add(1)
		_, _ = w.Write([]byte(`{"Items":[]}`))
	}))
	defer srv.Close()
	ep := Endpoint{Address: srv.URL + "/emby", RemoteServerID: "wrong", BackupLine: true, UserID: "u", AccessToken: "sensitive"}
	c := NewClient(nil)
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			if _, err := c.GetViews(t.Context(), ep); err == nil {
				t.Error("unverified endpoint allowed")
			}
		})
	}
	wg.Wait()
	if probes.Load() != 1 || private.Load() != 0 {
		t.Fatalf("probes=%d private=%d", probes.Load(), private.Load())
	}
	ep.RemoteServerID = "expected"
	if _, err := c.GetViews(t.Context(), ep); err != nil || private.Load() != 1 {
		t.Fatalf("expected verified access: %v", err)
	}
}
