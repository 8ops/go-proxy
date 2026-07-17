package main

import "net/http"

// newHealthMux 提供 actuator 风格健康检查接口。
func newHealthMux() http.Handler {
	mux := http.NewServeMux()
	ready := func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ready"))
	}
	mux.HandleFunc("/actuator/health/liveness", ready)
	mux.HandleFunc("/actuator/health/readiness", ready)
	return mux
}
