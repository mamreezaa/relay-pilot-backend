package main

import (
	"log"
	"net/http"
	"os"
	"time"
)

// listenAddr returns "127.0.0.1:8090", or PORT on the same address when it is
// set. The API has no login, so only this machine may reach it.
func listenAddr(getenv func(string) string) string {
	if port := getenv("PORT"); port != "" {
		return "127.0.0.1:" + port
	}
	return "127.0.0.1:8090"
}

// newServer returns a server for addr that limits how long a connection may take.
func newServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
}

func main() {
	addr := listenAddr(os.Getenv)
	log.Printf("listening on %s", addr)
	log.Fatal(newServer(addr, localOnly(newHandler())).ListenAndServe())
}
