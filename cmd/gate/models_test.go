package main

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSharedModelConfig(t *testing.T) {
	env := map[string]string{
		"XE_SERVE_RUNTIME": "one", "XE_SERVE_PORT": "9001", "XE_SERVE_PROXY_PORT": "8001", "XE_SERVE_MODEL": "first",
		"XE_SERVE_GEMMA_RUNTIME": "two", "XE_SERVE_GEMMA_PORT": "9002", "XE_SERVE_GEMMA_PROXY_PORT": "8001", "XE_SERVE_GEMMA_MODEL": "second",
	}
	load := func() error { _, err := ConfigFromEnv(func(k string) string { return env[k] }); return err }
	if err := load(); err != nil {
		t.Fatal(err)
	}
	for key, bad := range map[string]string{"XE_SERVE_MODEL": "second", "XE_SERVE_GEMMA_MODEL": "", "XE_SERVE_PORT": "9002", "XE_SERVE_GEMMA_PROXY_PORT": "8002"} {
		old := env[key]
		env[key] = bad
		if load() == nil {
			t.Errorf("accepted %s=%q", key, bad)
		}
		env[key] = old
	}
}

type switchDocker struct{ admissionDocker }

func (d *switchDocker) Stop(_ context.Context, name string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.stopErr != nil {
		return d.stopErr
	}
	d.stops++
	d.runtimes[name] = false
	return nil
}

func TestSharedModels(t *testing.T) {
	finish := make(chan struct{})
	backend := func(name, model string) BackendConfig {
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/health" {
				return
			}
			body, _ := io.ReadAll(r.Body)
			if r.URL.Path == "/stream" {
				w.Header().Set("Content-Type", "text/event-stream")
				io.WriteString(w, "data: hello\n\n")
				w.(http.Flusher).Flush()
				<-finish
			}
			io.WriteString(w, model+":"+string(body))
		}))
		t.Cleanup(up.Close)
		return BackendConfig{Name: name, Model: model, RuntimeName: model, HealthPath: "/health", UpstreamPort: up.Listener.Addr().(*net.TCPAddr).Port}
	}
	d := &switchDocker{admissionDocker{runtimes: map[string]bool{}}}
	c := Config{ConnectionIdleTimeoutSeconds: 3, StartupTimeoutSeconds: 2, PersistentProxy: &PersistentProxyConfig{Backends: []BackendConfig{
		{Name: "llama", RuntimeName: "llama"}, backend(xeServeBackend, "one"), backend(xeServeGemmaBackend, "two"),
	}}}
	s := NewPersistentServer(c, d)
	server := httptest.NewServer(s.modelHandler())
	defer server.Close()
	defer func() {
		select {
		case <-finish:
		default:
			close(finish)
		}
	}()
	request := func(method, path, body string, want int) string {
		t.Helper()
		req, _ := http.NewRequest(method, server.URL+path, strings.NewReader(body))
		resp, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		if err != nil || resp.StatusCode != want {
			t.Fatalf("%s: %d %s %v", path, resp.StatusCode, data, err)
		}
		return string(data)
	}
	list := request("GET", "/v1/models", "", 200)
	if !strings.Contains(list, `"id":"one"`) || !strings.Contains(list, `"id":"two"`) {
		t.Fatal(list)
	}
	request("GET", "/health", "", 200)
	for _, bad := range []string{"{", "{}", `{"model":"other"}`} {
		request("POST", "/v1/chat/completions", bad, 400)
	}
	if d.starts != 0 {
		t.Fatal("unexpected startup")
	}
	one, two := `{"model":"one","stream":true}`, `{"model":"two"}`
	resp, err := server.Client().Post(server.URL+"/stream", "application/json", strings.NewReader(one))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	buf := make([]byte, len("data: hello\n\n"))
	if _, err := io.ReadFull(resp.Body, buf); err != nil || string(buf) != "data: hello\n\n" {
		t.Fatal("stream not flushed", err)
	}
	request("POST", "/v1/chat/completions", two, 503)
	close(finish)
	if _, err := io.ReadAll(resp.Body); err != nil {
		t.Fatal(err)
	}
	d.mu.Lock()
	d.stopErr = errors.New("stop failed")
	d.mu.Unlock()
	request("POST", "/v1/chat/completions", two, 503)
	d.mu.Lock()
	d.stopErr = nil
	d.mu.Unlock()
	for _, model := range []string{"two", "one"} {
		body := `{"model":"` + model + `","messages":[]}`
		if got := request("POST", "/v1/chat/completions", body, 200); got != model+":"+body {
			t.Fatal(got)
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.starts != 3 || d.stops != 2 || d.runtimes["two"] || !d.runtimes["one"] {
		t.Fatal(d.starts, d.stops, d.runtimes)
	}
}
