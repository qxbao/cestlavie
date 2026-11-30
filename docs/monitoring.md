# Monitoring

The server logs every request and keeps a small set of Prometheus-text metrics. Code: `server/internal/obs`.

## Uptime check

`GET /healthz` returns `204` when the server is up and Postgres answers a ping within 2 seconds, and `503` otherwise.
Point an external uptime check (UptimeRobot, Better Stack, Cloudflare health check, a cron `curl`) at
`https://<PUBLIC_ORIGIN>/healthz`, expect `204`, check every 1 to 5 minutes. A passing `/healthz` is not logged, so a
frequent check does not fill the log; a failing one is.

```sh
curl -fsS -o /dev/null -w '%{http_code}\n' https://clv.qxbao.dev/healthz   # 204
```

## Request log

One JSON line per request on stdout (`docker compose logs app`):

```json
{"time":"...","level":"INFO","msg":"request","method":"POST","route":"/cestlavie.v1.LifeService/Choose","status":200,"duration_ms":12}
```

`route` is the RPC procedure, `/auth`, `/healthz` or `static` (every page and asset). The log never holds the query
string, headers, cookies, tokens, request bodies or the raw path of a page (a shared-Life link carries a token). Do not
add them.

## Metrics

`/metrics` is **not** on the public listener. It is served only when `METRICS_ADDR` is set, on its own listener.
In production set it to a loopback address inside the container, for example `METRICS_ADDR=127.0.0.1:9090` in the app's
`environment:` in `deploy/compose.yml`. Nothing publishes that port, so it is reachable only from inside the container.
Never set it to `:9090` together with a published port.

Read it on the VPS:

```sh
docker compose --env-file "$deploy_dir/.env" -f deploy/compose.yml exec app wget -qO- http://127.0.0.1:9090/metrics
```

To scrape it with a Prometheus or Grafana Agent on the same host, publish it to loopback only
(`"127.0.0.1:9090:9090"`) and bind `METRICS_ADDR=0.0.0.0:9090` in the container.

| Metric | Type | Meaning |
|---|---|---|
| `cestlavie_http_requests_total{route,code}` | counter | requests by RPC procedure (or bucket) and HTTP status |
| `cestlavie_http_request_duration_seconds{route}` | histogram | latency by route |
| `cestlavie_souls_created_total` | counter | Souls started (`StartLife`) |
| `cestlavie_lives_finished_total{status}` | counter | Souls closed into the Chronicle (`dissolved`, `abided`) |
| `cestlavie_soul_cache_total{result}` | counter | Requests whose Soul came from the cache (`hit`) or a replay (`miss`), ADR 0025 |
| `cestlavie_db_pool_connections_{acquired,idle,max}` | gauge | Postgres pool |
| `cestlavie_db_pool_acquire_wait_seconds_total` | gauge | time spent waiting for a pooled connection |

Counters restart at zero when the app restarts (a deployment); use `rate()` or `increase()`. Useful first checks: a
rising share of `code="500"` on one procedure, a `_duration_seconds` p95 over a second, `connections_acquired` close
to `connections_max`.
