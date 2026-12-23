package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/billy4479/yt/internal/api"
	"github.com/billy4479/yt/internal/ytdlp"
)

func main() {
	defaultAddr := os.Getenv("ADDR")
	if defaultAddr == "" {
		defaultAddr = ":8080"
	}
	addr := flag.String("addr", defaultAddr, "HTTP listen address")
	flag.Parse()

	mux := http.NewServeMux()
	apiHandler := api.NewHandler(ytdlp.NewRunner())
	apiHandler.Register(mux)
	mux.Handle("/", spaHandler())

	log.Printf("listening on %s", *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatal(err)
	}
}
