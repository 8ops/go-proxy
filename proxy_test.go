package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestProxyForwardsByHost(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/echo" {
			t.Errorf("path = %s, want /echo", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("X-Upstream", "ok")
		_, _ = w.Write(body)
	}))
	defer upstream.Close()

	proxy := httptest.NewServer(newProxy(defaultTimeout))
	defer proxy.Close()

	req, err := http.NewRequest(http.MethodPost, proxy.URL+"/echo", strings.NewReader("hello"))
	if err != nil {
		t.Fatal(err)
	}
	req.Host = strings.TrimPrefix(upstream.URL, "http://")
	req.Header.Set("Content-Type", "text/plain")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got := resp.Header.Get("X-Upstream"); got != "ok" {
		t.Errorf("X-Upstream = %q, want ok", got)
	}
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "hello" {
		t.Errorf("body = %q, want hello", string(body))
	}
}

func TestProxyAllMethods(t *testing.T) {
	methods := []string{
		http.MethodGet, http.MethodHead, http.MethodPost,
		http.MethodPut, http.MethodPatch, http.MethodDelete,
		http.MethodOptions,
	}

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Method", r.Method)
		if r.Method != http.MethodHead {
			_, _ = w.Write([]byte(r.Method))
		}
	}))
	defer upstream.Close()

	proxy := httptest.NewServer(newProxy(defaultTimeout))
	defer proxy.Close()

	host := strings.TrimPrefix(upstream.URL, "http://")
	for _, method := range methods {
		req, err := http.NewRequest(method, proxy.URL+"/", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Host = host

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s: %v", method, err)
		}
		resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s: status = %d, want 200", method, resp.StatusCode)
		}
		if got := resp.Header.Get("X-Method"); got != method {
			t.Errorf("%s: X-Method = %q", method, got)
		}
	}
}

func TestProxyTimeout(t *testing.T) {
	timeout := 200 * time.Millisecond
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(timeout + 300*time.Millisecond)
		_, _ = w.Write([]byte("late"))
	}))
	defer upstream.Close()

	proxy := httptest.NewServer(newProxy(timeout))
	defer proxy.Close()

	req, err := http.NewRequest(http.MethodGet, proxy.URL+"/", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = strings.TrimPrefix(upstream.URL, "http://")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		// transport 超时也可能直接返回错误
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		t.Fatal("expected gateway/timeout error, got 200")
	}
}
