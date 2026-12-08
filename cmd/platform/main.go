package main

import (
	"log"
	"net/http"
	"os"

	"open_live_platform/internal/publicapp"
)

func main() {
	server := publicapp.NewServer()
	addr := publicapp.Address(os.Getenv("HOST"), os.Getenv("PORT"))

	log.Printf("open live platform listening on %s", addr)
	if err := http.ListenAndServe(addr, server.Handler()); err != nil {
		log.Fatal(err)
	}
}
