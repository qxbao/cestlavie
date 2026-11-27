// Command server runs the C'est la vie ConnectRPC API.
//
//	DATABASE_URL=postgres://... CONTENT_DIR=content ADDR=:8080 go run ./cmd/server
package main

import (
	"context"
	"log"
	"net/http"
	"os"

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
	if err := store.Migrate(ctx, dsn); err != nil {
		log.Fatal(err)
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
	mux := http.NewServeMux()
	accounts.Register(mux)
	mux.Handle(rpc.NewHandler(store.New(pool), bundle, accounts))
	registerDev(mux, contentDir)
	addr := env("ADDR", ":8080")
	log.Printf("listening on %s (content %s)", addr, bundle.Version)
	log.Fatal(http.ListenAndServe(addr, mux))
}
