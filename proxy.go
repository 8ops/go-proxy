package main

import (
	"net/http"
	"net/http/httputil"
	"time"
)

const defaultTimeout = 10 * time.Second

// newProxy 根据请求 Host 头转发到真实上游，支持全部 HTTP Method。
func newProxy(timeout time.Duration) http.Handler {
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	return &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			req.URL.Scheme = "http"
			req.URL.Host = req.Host
			req.RequestURI = ""
		},
		Transport: &http.Transport{
			ResponseHeaderTimeout: timeout,
			IdleConnTimeout:       timeout,
		},
	}
}
