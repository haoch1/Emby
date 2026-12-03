package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"emby/internal/service"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestAllFrontendWailsMethodsBoundOnMainApp(t *testing.T) {
	ts, err := os.ReadFile(filepath.Join("frontend", "src", "lib", "api", "wails.ts"))
	if err != nil {
		t.Fatal(err)
	}
	adapter := string(ts)
	if !strings.Contains(adapter, "Call.ByName(\x60main.App.${method}\x60, ...args)") {
		t.Fatal("frontend adapter no longer dispatches through main.App")
	}
	pattern := regexp.MustCompile(`call<[^>]+>\('([A-Za-z0-9_]+)'((?:,\s*[A-Za-z_][A-Za-z0-9_]*)*)\)`)
	matches := pattern.FindAllStringSubmatch(adapter, -1)
	if len(matches) == 0 {
		t.Fatal("no RPC methods found in frontend adapter")
	}
	if count := strings.Count(adapter, "=> call<"); count != len(matches) {
		t.Fatalf("parsed %d of %d adapter calls", len(matches), count)
	}

	svc, err := service.New(service.Options{DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { service.Shutdown(svc) })
	app := &App{App: svc}
	appType := reflect.TypeOf(app)
	application.New(application.Options{Name: "Emby RPC test"})
	bindings := application.NewBindings(nil, nil)
	if err := bindings.Add(application.NewService(app)); err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]bool, len(matches))
	for _, match := range matches {
		name := match[1]
		if seen[name] {
			t.Errorf("adapter dispatches %s more than once", name)
		}
		seen[name] = true
		method, ok := appType.MethodByName(name)
		if !ok {
			t.Errorf("missing main.App.%s", name)
			continue
		}
		// The test package's import path may differ from the executable's main package.
		bound := bindings.Get(&application.CallOptions{MethodName: appType.Elem().PkgPath() + ".App." + name})
		if bound == nil {
			t.Errorf("Wails did not bind %s", name)
			continue
		}
		count := len(bound.Inputs)
		if count > 0 && method.Type.In(1) == reflect.TypeFor[context.Context]() {
			count--
		}
		if want := strings.Count(match[2], ","); count != want {
			t.Errorf("%s takes %d RPC arguments, adapter passes %d", name, count, want)
		}
		if method.Type.NumOut() == 0 || method.Type.Out(method.Type.NumOut()-1) != reflect.TypeFor[error]() {
			t.Errorf("%s does not return error as its final result", name)
		}
	}
	for method := range appType.Methods() {
		if !seen[method.Name] {
			t.Errorf("unexpected main.App method %s", method.Name)
		}
	}
	getSession := bindings.Get(&application.CallOptions{MethodName: appType.Elem().PkgPath() + ".App.GetSession"})
	if getSession == nil {
		t.Fatal("GetSession is not bound")
	}
	result, err := getSession.Call(t.Context(), []json.RawMessage{})
	if err != nil || result != (service.SessionState{}) {
		t.Fatalf("empty-server startup: result=%+v, err=%v", result, err)
	}
	t.Logf("verified %d exact window and service RPC bindings", len(seen))
}

func TestInitialWindowSize(t *testing.T) {
	cases := []struct {
		name string
		work application.Rect
		want [2]int
	}{
		{name: "large desktop", work: application.Rect{Width: 1920, Height: 1040}, want: [2]int{1240, 780}},
		{name: "scaled laptop", work: application.Rect{Width: 1536, Height: 824}, want: [2]int{1240, 708}},
		{name: "compact screen", work: application.Rect{Width: 1280, Height: 680}, want: [2]int{1100, 584}},
		{name: "zero work area", work: application.Rect{}, want: [2]int{1240, 780}},
	}
	for _, tc := range cases {
		w, h := initialWindowSize(tc.work)
		if w != tc.want[0] || h != tc.want[1] {
			t.Errorf("%s: got (%d, %d), want (%d, %d)", tc.name, w, h, tc.want[0], tc.want[1])
		}
	}
}
