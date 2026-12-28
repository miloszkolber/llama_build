package main

import (
	"bytes"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"
)

func probe(url string) error {
	client := &http.Client{
		Timeout:       2 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return nil
}

// selectKind returns the runtime name to probe. An explicit llama or whisper
// argument wins. Otherwise the kind follows PID 1's command line, so one
// shared image health-checks whichever server it is running.
func selectKind(arg string, pid1Cmdline []byte) string {
	if arg == "llama" || arg == "whisper" {
		return arg
	}
	if bytes.Contains(pid1Cmdline, []byte("whisper")) {
		return "whisper"
	}
	return "llama"
}

func target(kind string, getenv func(string) string) string {
	key, port, path := "LLAMA_ARG_PORT", "9668", "/health"
	if kind == "whisper" {
		key, port, path = "WHISPER_PORT", "9670", "/health"
	}
	if value := getenv(key); value != "" {
		port = value
	}
	return "http://" + net.JoinHostPort("127.0.0.1", port) + path
}

func main() {
	if len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "usage: probe [llama|whisper|auto|URL]")
		os.Exit(2)
	}
	arg := ""
	if len(os.Args) == 2 {
		arg = os.Args[1]
	}
	var url string
	switch {
	case arg == "llama" || arg == "whisper":
		url = target(arg, os.Getenv)
	case arg == "" || arg == "auto":
		cmdline, _ := os.ReadFile("/proc/1/cmdline")
		url = target(selectKind("", cmdline), os.Getenv)
	default:
		url = arg
	}
	if err := probe(url); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
