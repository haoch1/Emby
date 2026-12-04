package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"emby/internal/store"
)

func TestSyncServerLinesPreservesLocalSelectionAndChecksIdentityAtSwitch(t *testing.T) {
	var probes, syncs atomic.Int32
	backup := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		probes.Add(1)
		if r.URL.Path != "/System/Info/Public" || r.Header.Get("X-Emby-Token") != "" {
			t.Errorf("backup received more than an anonymous identity check: %s", r.URL)
		}
		fmt.Fprint(w, `{"Id":"other-server"}`)
	}))
	defer backup.Close()
	login := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		syncs.Add(1)
		if r.URL.Path != "/emby/System/Ext/ServerDomains" || r.Header.Get("X-Emby-Token") != "primary-token" || r.Method != http.MethodGet {
			t.Errorf("unexpected synchronization request %s %s", r.Method, r.URL)
		}
		fmt.Fprintf(w, `{"ok":true,"data":[
			{"name":"duplicate login","url":"http://%s/emby/"},
			{"name":"remote rename","url":"https://MANUAL.example:443/"},
			{"name":"new route","url":"%s"},
			{"name":"duplicate new route","url":"%s/"},
			{"name":"credential-bearing","url":"https://example.org/stream?api_key=invalid"},
			{"url":"not-a-url"}]}`, r.Host, backup.URL, backup.URL)
	}))
	defer login.Close()
	a := newTestApp(t, Options{})
	p, err := a.store.UpsertServer(store.ServerProfile{ID: "s", Address: login.URL, UserID: "u", RemoteServerID: "current"}, "primary-token", true)
	if err != nil {
		t.Fatal(err)
	}
	p, err = a.store.SaveServerLine(p.ID, store.ServerLine{ID: "manual", Name: "hand entered", Address: "https://manual.example"}, "manual-token")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.store.SwitchServerLine(p.ID, "manual"); err != nil {
		t.Fatal(err)
	}
	var discovered string
	for range 2 {
		updated, err := a.SyncServerLines(t.Context(), p.ID)
		if err != nil || len(updated.Lines) != 3 || updated.ActiveLineID != "manual" || updated.Lines[1].Name != "hand entered" {
			t.Fatalf("sync changed manual settings: %+v error=%v", updated, err)
		}
		line := updated.Lines[2]
		if line.Address != backup.URL || line.Active || line.Primary || discovered != "" && discovered != line.ID {
			t.Fatalf("invalid standby line: %+v", line)
		}
		discovered = line.ID
		data, _ := json.Marshal(updated)
		if bytes.Contains(data, []byte("primary-token")) || bytes.Contains(data, []byte("manual-token")) {
			t.Error("profile contains credentials")
		}
	}
	manual, err := a.store.ResolveEndpoint(p.ID)
	if err != nil || manual.AccessToken != "manual-token" || syncs.Load() != 2 || probes.Load() != 0 {
		t.Fatalf("unexpected sync side effects: syncs=%d probes=%d err=%v", syncs.Load(), probes.Load(), err)
	}
	if _, err := a.SwitchServerLine(t.Context(), p.ID, discovered); err == nil || probes.Load() != 1 {
		t.Fatalf("accepted a different server: probes=%d error=%v", probes.Load(), err)
	}
	latest, _ := a.store.FindServer(p.ID)
	if latest.ActiveLineID != "manual" {
		t.Fatalf("denied switch changed active line: %s", latest.ActiveLineID)
	}
}
