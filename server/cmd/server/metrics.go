package main

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"cestlavie/server/internal/obs"
)

// registerPoolGauges exposes the connection pool's state at scrape time.
func registerPoolGauges(pool *pgxpool.Pool) {
	gauge := func(name, help string, f func(*pgxpool.Stat) float64) {
		obs.RegisterGauge(name, help, func() float64 { return f(pool.Stat()) })
	}
	gauge("cestlavie_db_pool_connections_acquired", "Connections in use.", func(s *pgxpool.Stat) float64 { return float64(s.AcquiredConns()) })
	gauge("cestlavie_db_pool_connections_idle", "Idle connections.", func(s *pgxpool.Stat) float64 { return float64(s.IdleConns()) })
	gauge("cestlavie_db_pool_connections_max", "Maximum pool size.", func(s *pgxpool.Stat) float64 { return float64(s.MaxConns()) })
	gauge("cestlavie_db_pool_acquire_wait_seconds_total", "Total time spent waiting for a connection.", func(s *pgxpool.Stat) float64 { return s.AcquireDuration().Seconds() })
}
