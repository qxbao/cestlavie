// Command server runs the C'est la vie ConnectRPC API.
//
//	DATABASE_URL=postgres://... CONTENT_DIR=content ADDR=:8080 go run ./cmd/server
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"cestlavie/server/content"
	"cestlavie/server/internal/rpc"
	"cestlavie/server/internal/store"
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	ctx := context.Background()
	dsn := env("DATABASE_URL", "postgres://cestlavie:cestlavie@127.0.0.1:55432/cestlavie?sslmode=disable")

	contentDir := env("CONTENT_DIR", "content")
	bundle, err := content.Load(os.DirFS(contentDir))
	if err != nil {
		log.Fatalf("invalid content: %v", err)
	}
	webDir := os.Getenv("WEB_DIR")
	if webDir != "" {
		if _, err := os.Stat(filepath.Join(webDir, "index.html")); err != nil {
			log.Fatalf("invalid web build: %v", err)
		}
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	accounts, err := rpc.NewAccounts(pool, env("PUBLIC_ORIGIN", "http://localhost:5173"), map[string]rpc.OAuthCredentials{
		"google":  {ClientID: os.Getenv("GOOGLE_CLIENT_ID"), ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET")},
		"discord": {ClientID: os.Getenv("DISCORD_CLIENT_ID"), ClientSecret: os.Getenv("DISCORD_CLIENT_SECRET")},
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := store.Migrate(ctx, dsn); err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	accounts.Register(mux)
	mux.Handle(rpc.NewHandler(store.New(pool), bundle, accounts))
	registerDev(mux, contentDir)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	if webDir != "" {
		web := http.FileServer(http.Dir(webDir))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				http.NotFound(w, r)
				return
			}
			// Revalidate the page and service worker after a deployment.
			w.Header().Set("Cache-Control", "no-cache")
			web.ServeHTTP(w, r)
		})
	}
	addr := env("ADDR", ":8080")
	log.Printf("listening on %s (content %s)", addr, bundle.Version)
	log.Fatal(http.ListenAndServe(addr, mux))
}
