// A tiny web app for the DeployHero MCP + GitHub Actions guide. It answers
// / with a greeting and /version with the release marker in VERSION, so a
// reader can check which revision the public URL actually serves.
package main

import (
	_ "embed"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
)

//go:embed VERSION
var version string

func release() string { return strings.TrimSpace(version) }

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintf(w, "Hello from the DeployHero MCP demo (release %s)\n", release())
	})
	mux.HandleFunc("/version", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprintf(w, "{\"release\":%q}\n", release())
	})
	return mux
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("listening on :%s, release %s", port, release())
	log.Fatal(http.ListenAndServe(":"+port, handler()))
}
