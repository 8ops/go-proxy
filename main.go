package main

import (
	"log"
	"net/http"
)

func main() {
	go func() {
		health := &http.Server{
			Addr:    ":8181",
			Handler: newHealthMux(),
		}
		log.Println("health listening on :8181")
		log.Fatal(health.ListenAndServe())
	}()

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      newProxy(defaultTimeout),
		ReadTimeout:  defaultTimeout,
		WriteTimeout: defaultTimeout,
		IdleTimeout:  defaultTimeout,
	}
	log.Println("proxy listening on :8080")
	log.Fatal(srv.ListenAndServe())
}
