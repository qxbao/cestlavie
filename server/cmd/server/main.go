// Command server runs the C'est la vie ConnectRPC API.
//
//	DATABASE_URL=postgres://... ADDR=:8080 ./server        # a release binary: content and web app are embedded
//	CONTENT_DIR=content WEB_DIR=web/dist go run ./cmd/server # development: read both from disk
package main

import (
	"context"
	"io/fs"
	"log"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"cestlavie/server/assets"
	"cestlavie/server/content"
	"cestlavie/server/internal/obs"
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

	// CONTENT_DIR and WEB_DIR override the assets embedded in the binary (make assets), for development.
	contentDir := os.Getenv("CONTENT_DIR")
	var contentFS fs.FS
	if contentDir != "" {
		contentFS = os.DirFS(contentDir)
	} else if embedded, ok := assets.Content(); ok {
		contentFS = embedded
	} else {
		log.Fatal("no content: this binary was built without embedded assets (run make build), or set CONTENT_DIR")
	}
	bundle, err := content.Load(contentFS)
	if err != nil {
		log.Fatalf("invalid content: %v", err)
	}
	var webFS fs.FS
	if webDir := os.Getenv("WEB_DIR"); webDir != "" {
		if _, err := os.Stat(filepath.Join(webDir, "index.html")); err != nil {
			log.Fatalf("invalid web build: %v", err)
		}
		webFS = os.DirFS(webDir)
	} else if embedded, ok := assets.Web(); ok {
		webFS = embedded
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
	if contentDir != "" {
		registerDev(mux, contentDir) // the dev review API writes content files, so it needs a directory
	}
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	if webFS != nil {
		web := http.FileServerFS(webFS)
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
	registerPoolGauges(pool)
	if maddr := os.Getenv("METRICS_ADDR"); maddr != "" {
		// Metrics are served on their own listener, never on the public mux; bind it to loopback or a private network.
		go func() {
			log.Printf("metrics on %s/metrics", maddr)
			mm := http.NewServeMux()
			mm.Handle("GET /metrics", obs.Handler())
			log.Fatal((&http.Server{Addr: maddr, Handler: mm, ReadHeaderTimeout: 5 * time.Second}).ListenAndServe())
		}()
	}
	addr := env("ADDR", ":8080")
	log.Printf("listening on %s (content %s)", addr, bundle.Version)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger) // the RPC layer logs the causes of Internal errors through the default logger
	// Timeouts bound a slow or stalled client; a replay of a long Soul fits well inside the write timeout.
	srv := &http.Server{Addr: addr, Handler: obs.Middleware(logger, mux), ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout: 30 * time.Second, WriteTimeout: 2 * time.Minute, IdleTimeout: 2 * time.Minute}
	log.Fatal(srv.ListenAndServe())
}
