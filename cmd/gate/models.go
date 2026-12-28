package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"
)

func (s *PersistentServer) serveModels(ctx context.Context, l net.Listener) {
	defer s.wg.Done()
	log.Printf("listening on %s for shared xe-serve models", l.Addr())
	server := &http.Server{
		Handler: s.modelHandler(), ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout: s.config.ConnectionIdleTimeout(), IdleTimeout: s.config.ConnectionIdleTimeout(),
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	if err := server.Serve(l); err != nil && ctx.Err() == nil {
		log.Printf("xe-serve listener: %v", err)
	}
	// Listener closure does not close established HTTP sessions.
	_ = server.Close()
}

// Reset deadlines per I/O operation so long generations are not cut off
// by an absolute timeout, but a stalled stream cannot hold the GPU forever.
type modelConn struct {
	net.Conn
	idle time.Duration
}

func (c modelConn) Read(p []byte) (int, error) {
	_ = c.SetReadDeadline(time.Now().Add(c.idle))
	return c.Conn.Read(p)
}

func (c modelConn) Write(p []byte) (int, error) {
	_ = c.SetWriteDeadline(time.Now().Add(c.idle))
	return c.Conn.Write(p)
}

func (s *PersistentServer) modelHandler() http.Handler {
	var catalog []map[string]any
	routes := map[string]BackendConfig{}
	for _, b := range s.config.PersistentProxy.Backends {
		if b.Model != "" {
			routes[b.Model] = b
			catalog = append(catalog, map[string]any{"id": b.Model, "object": "model", "owned_by": "xe-serve", "created": 0})
		}
	}
	timeout := s.config.ConnectionIdleTimeout()
	transport := &http.Transport{
		DisableKeepAlives: true,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			conn, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, network, addr)
			if err != nil {
				return nil, err
			}
			return modelConn{conn, timeout}, nil
		},
		ResponseHeaderTimeout: timeout,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fail := func(code int, message string) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(code)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"message": message}})
		}
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			switch r.URL.Path {
			case "/health", "/healthz":
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, "{\"status\":\"ok\"}\n")
				return
			case "/v1/models":
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]any{"object": "list", "data": catalog})
				return
			}
		} else if r.Method != http.MethodPost {
			fail(405, "Unsupported method")
			return
		}
		model := r.URL.Query().Get("model")
		if r.Method == http.MethodPost {
			// Buffer only the bounded request, never the streamed response.
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<20))
			if err != nil {
				var limit *http.MaxBytesError
				if errors.As(err, &limit) {
					fail(413, "Request exceeds 64 MiB")
				} else {
					fail(400, "Could not read request")
				}
				return
			}
			var request struct {
				Model string `json:"model"`
			}
			if json.Unmarshal(body, &request) != nil {
				fail(400, "Invalid JSON request")
				return
			}
			model = request.Model
			r.Body = io.NopCloser(bytes.NewReader(body))
			r.ContentLength = int64(len(body))
			r.TransferEncoding = nil
		}
		b, ok := routes[model]
		if !ok {
			fail(400, "Specify a configured xe-serve model")
			return
		}
		if !s.acquire(r.Context(), b) {
			fail(503, "Runtime is unavailable")
			return
		}
		defer s.release(b.Name)
		target := &url.URL{Scheme: "http", Host: fmt.Sprintf("127.0.0.1:%d", b.UpstreamPort)}
		proxy := httputil.ReverseProxy{
			Rewrite:   func(p *httputil.ProxyRequest) { p.SetURL(target) },
			Transport: transport, FlushInterval: -1,
		}
		proxy.ServeHTTP(w, r)
	})
}
