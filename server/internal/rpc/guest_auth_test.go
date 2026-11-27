package rpc_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	pb "cestlavie/server/gen/cestlavie/v1"
	"cestlavie/server/gen/cestlavie/v1/cestlaviev1connect"
	"cestlavie/server/internal/rpc"
	"cestlavie/server/internal/store"
	"cestlavie/server/internal/store/sqlcgen"
)

// Fail token lookups at the Postgres boundary while exercising the public RPC.
type failingGuestDB struct {
	sqlcgen.DBTX
	err error
}

func (db *failingGuestDB) QueryRow(context.Context, string, ...any) pgx.Row {
	return guestLookupFailure{err: db.err}
}

type guestLookupFailure struct{ err error }

func (r guestLookupFailure) Scan(...any) error { return r.err }

func TestGuestLookupFailure(t *testing.T) {
	list := func(lookupErr error) error {
		db := &failingGuestDB{err: lookupErr}
		mux := http.NewServeMux()
		mux.Handle(rpc.NewHandler(store.New(db), nil))
		server := httptest.NewServer(mux)
		defer server.Close()
		client := cestlaviev1connect.NewLifeServiceClient(server.Client(), server.URL)
		req := connect.NewRequest(&pb.ListSoulsRequest{})
		req.Header().Set("Authorization", "Bearer existing-guest-token")
		_, err := client.ListSouls(t.Context(), req)
		return err
	}

	if err := list(errors.New("database connection closed")); connect.CodeOf(err) != connect.CodeInternal {
		t.Errorf("database failure should return Internal, got %v", err)
	}
	if err := list(pgx.ErrNoRows); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Errorf("missing or retired guest should return Unauthenticated, got %v", err)
	}
}
