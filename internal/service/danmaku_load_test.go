package service

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"emby/internal/store"
)

func TestLatestDanmakuSelectionCancelsSlowerRequest(t *testing.T) {
	started, cancelled := make(chan struct{}), make(chan struct{})
	release := make(chan struct{})
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v2/comment/1":
			close(started)
			select {
			case <-r.Context().Done():
				close(cancelled)
			case <-release:
			}
		case "/api/v2/comment/2":
			_, _ = io.WriteString(w, `{"comments":[{"p":"2,1,16777215","m":"second"}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer source.Close()
	defer close(release)
	app := newTestApp(t, Options{})
	if _, err := app.store.UpsertServer(store.ServerProfile{ID: "server", Address: "http://localhost", UserID: "u"}, "token", true); err != nil {
		t.Fatal(err)
	}
	if _, err := app.store.SaveDanmakuSources([]store.DanmakuSource{{ID: "src", Address: source.URL}}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	first := make(chan error, 1)
	go func() {
		_, err := app.LoadDanmakuComments(ctx, "item", 1, "src")
		first <- err
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("first source request never started")
	}
	data, err := app.LoadDanmakuComments(ctx, "item", 2, "src")
	if err != nil || data.Status.EpisodeID != 2 || len(data.Comments) != 1 {
		t.Fatalf("latest selection: %+v, %v", data, err)
	}
	select {
	case <-cancelled:
	case <-ctx.Done():
		t.Fatal("superseded source request was not cancelled")
	}
	if err := <-first; !errors.Is(err, context.Canceled) {
		t.Fatalf("superseded request returned %v", err)
	}
	status, err := app.GetDanmakuStatus(ctx, "item")
	if err != nil || status != data.Status {
		t.Fatalf("retained binding: %+v, %v", status, err)
	}
}
