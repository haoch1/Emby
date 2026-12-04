package media

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"emby/internal/netx"
)

func TestDomainExtensionOnlyContactsLoginOrigin(t *testing.T) {
	foreign := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("followed extension redirect")
	}))
	defer foreign.Close()
	for _, tc := range []struct {
		status  int
		reply   string
		wantErr bool
	}{{200, `{"ok":true,"data":[{"name":"A","url":"https://a.example"}]}`, false}, {200, `{"ok":false}`, true},
		{200, "invalid", true}, {404, "", false}, {401, "", true}, {403, "", true}, {302, "", true}, {429, "", true}} {
		t.Run(http.StatusText(tc.status)+tc.reply, func(t *testing.T) {
			var extension, views atomic.Int32
			client, ep := libraryFixture(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("X-Emby-Token") != "secret" || len(r.URL.Query()) != 0 {
					t.Errorf("incorrect credential transport for %s", r.URL.Path)
				}
				switch r.URL.Path {
				case "/tenant/emby/System/Ext/ServerDomains":
					extension.Add(1)
					w.Header().Set("Location", foreign.URL)
					w.WriteHeader(tc.status)
					io.WriteString(w, tc.reply)
				case "/Users/u/Views":
					views.Add(1)
					io.WriteString(w, `{"Items":[]}`)
				default:
					t.Errorf("unexpected %s", r.URL)
				}
			})
			ep.AccessToken = "secret"
			got, err := client.ServerDomains(t.Context(), ep.Address+"/tenant/emby/", ep.AccessToken)
			if (err != nil) != tc.wantErr || extension.Load() != 1 || (len(got) == 1) != (tc.status == 200 && !tc.wantErr) {
				t.Fatalf("result=%+v err=%v hits=%d", got, err, extension.Load())
			}
			_, err = client.GetViews(t.Context(), ep)
			if tc.status == 429 {
				if !blocksLibraryRequests(err) || views.Load() != 0 {
					t.Errorf("lost server rate limit: %v, views=%d", err, views.Load())
				}
			} else if err != nil || views.Load() != 1 {
				t.Errorf("extension failure disabled normal API: %v, views=%d", err, views.Load())
			}
		})
	}
}

func TestDomainExtensionRespectsCanceledCall(t *testing.T) {
	client := NewClient(netx.NewManager(netx.Policy{ProxyMode: "direct"}))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := client.ServerDomains(ctx, "http://127.0.0.1", "secret"); err != context.Canceled {
		t.Fatalf("canceled request: %v", err)
	}
}

func TestSlowOptionalDomainExtensionKeepsCurrentLines(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer server.Close()
	client := NewClient(netx.NewManager(netx.Policy{ProxyMode: "direct"}))
	got, err := client.ServerDomains(t.Context(), server.URL, "secret")
	if err != nil || len(got) != 0 || requests.Load() != 1 {
		t.Fatalf("timed out extension: domains=%v requests=%d error=%v", got, requests.Load(), err)
	}
}
