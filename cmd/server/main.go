package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/caleberi/campus-simulation/internal/api"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	dataDir := flag.String("data", "", "path to data directory")
	flag.Parse()

	dir := *dataDir
	if dir == "" {
		dir = api.ResolveDataDir()
	}

	srv, err := api.NewServer(dir)
	if err != nil {
		log.Fatalf("init server: %v", err)
	}

	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	fmt.Printf("campus sim engine listening on %s (data=%s)\n", *addr, dir)
	log.Fatal(httpServer.ListenAndServe())
}
