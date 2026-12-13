package main

import (
	"log"
	"net/http"
	"os"
)

// listenAddr returns ":8090" unless PORT is set.
func listenAddr(getenv func(string) string) string {
	if port := getenv("PORT"); port != "" {
		return ":" + port
	}
	return ":8090"
}

func main() {
	addr := listenAddr(os.Getenv)
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, newHandler()))
}
