package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/DreamCo-Technologies/dreamco-go-cloud/internal/gateway"
)

func main() {
	key := []byte(os.Getenv("BUDDY_HMAC_KEY"))
	repo := os.Getenv("DREAMCO_REPOSITORY")
	if repo == "" { repo = os.Getenv("GITHUB_REPOSITORY") }
	addr := os.Getenv("ADDR")
	if addr == "" { addr = ":8080" }
	if !strings.HasPrefix(addr, ":") { log.Fatal("ADDR must be a local listen address such as :8080") }
	server := &http.Server{Addr: addr, Handler: gateway.NewHandler(key, repo), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("DreamCo Go gateway listening on %s; readiness requires a provisioned HMAC key and repository identity", addr)
	log.Fatal(server.ListenAndServe())
}
