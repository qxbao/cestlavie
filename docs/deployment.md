# Deploy to the Raspberry Pi

C'est la vie uses the qxbaov3 deployment pattern. A push to `main` or a manual
dispatch on `main` runs `make check`, `make check-slow`, and
`make content-release`. GitHub Actions then publishes an ARM64 image to
`ghcr.io/qxbao/cestlavie`. The repository's `cestlavie` runner on the Pi deploys
that image by digest to the `production` environment. The workflow uses the
repository's `GITHUB_TOKEN` for GHCR.

The server is a single binary that embeds the built web app and `content/` (`make assets`, `go:embed`; the Dockerfile does the same), so the image holds only the binary and CA certificates. `CONTENT_DIR` and `WEB_DIR` override the embedded copies and are for development only. Docker Compose serves the web app, ConnectRPC and OAuth on one origin.
The app listens on the Pi's loopback port 3300. Postgres uses a named volume and
is reachable from the app over the Compose network. Health check, request log and metrics: [`docs/monitoring.md`](monitoring.md).

## First deployment

1. Confirm that `.github/workflows/cd.yml` is present and enabled. The
   repository's Bint hook protects workflow files.
2. In GitHub's runner settings, check that `RPiCestLaVie` is online with the
   `cestlavie` label.
3. On the Pi, check `~/qxbao/cestlavie/.env` against
   `deploy/.env.example`. The file contains a generated hex password. Keep it
   with the database volume because Postgres uses it when initializing the
   volume.
4. In Cloudflare Zero Trust, add the published application route
   `clv.qxbao.dev` to the Pi's existing tunnel. Choose type `HTTP` and
   service `127.0.0.1:3300`. If using a different hostname, update
   `PUBLIC_ORIGIN` in the Pi's `.env` before deploying, and the absolute
   URLs (canonical, Open Graph, sitemap) in `web/index.html`,
   `web/public/robots.txt` and `web/public/sitemap.xml`.
5. Push the workflow to `main` and check the CD run. After the first
   successful deployment, open the public URL and check `/healthz` for 204.
6. To enable sign-in, register `/auth/google/callback` and
   `/auth/discord/callback` on `PUBLIC_ORIGIN` with the providers (Google: the
   `cestlavie` Cloud project, Google Auth Platform, a Web application client
   with origin `https://clv.qxbao.dev`, published to production; scope
   `openid` only; Discord: an application with that redirect, scope
   `identify`), add the
   corresponding ID and secret pairs to the Pi's `.env`, and rerun CD.

## During a deployment

The runner pulls the image and waits for Postgres, then stops the app and makes
a verified PostgreSQL archive before starting the new app. The app applies
the embedded goose migrations at startup. The deploy waits for the database
health endpoint and requests the web index before recording the digest.

On the Pi, archives live under `~/qxbao/cestlavie/backups` for 30 days.
The `image` file in the deployment directory records the last healthy image.
A failed upgrade after the backup leaves the new app stopped. Inspect the
Actions log and use the named backup to recover if a migration changed the
schema. Confirm the older image is compatible with the recovered database
before restarting it.

## Nightly backups

`deploy/backup.sh` archives the database every night while the app keeps
running. It restores each archive into a scratch database and checks that
the tables and the goose migration version match the live database, so an
archive that cannot be restored fails the run. It keeps `daily-*.dump` for 14
days and one `weekly-*.dump` per ISO week for 12 weeks, next to the
`pre-deploy-*.dump` archives. It takes the deployment lock, so it waits for a
running deployment to finish.

Install it once on the Pi as a systemd user timer. `CHECKOUT` is a checkout of
the repository on the Pi, updated with `git pull` when `deploy/` changes.

```sh
CHECKOUT="$HOME/qxbao/cestlavie-src"
mkdir -p ~/.config/systemd/user
cat > ~/.config/systemd/user/cestlavie-backup.service <<EOF
[Unit]
Description=C'est la vie nightly database backup

[Service]
Type=oneshot
ExecStart=/usr/bin/bash $CHECKOUT/deploy/backup.sh $HOME/qxbao/cestlavie
EOF
cat > ~/.config/systemd/user/cestlavie-backup.timer <<EOF
[Unit]
Description=Run the C'est la vie backup every night

[Timer]
OnCalendar=*-*-* 03:30:00
Persistent=true
RandomizedDelaySec=10m

[Install]
WantedBy=timers.target
EOF
systemctl --user daemon-reload
systemctl --user enable --now cestlavie-backup.timer
loginctl enable-linger "$USER"   # run the timer without a login session
systemctl --user start cestlavie-backup.service && journalctl --user -u cestlavie-backup -n 5
```

A failed run shows in `systemctl --user list-timers` and in
`journalctl --user -u cestlavie-backup`. All archives live on the Pi's own
disk: copy `backups/` off the Pi as well (another machine, or object storage
with `rclone`), or a lost SD card loses the database and its archives
together.

## Restoring

`deploy/restore.sh <deployment directory> <archive> [image digest]` stops the
app, archives the current database as `backups/pre-restore-*.dump`, restores
the archive into a fresh database and starts the app on the recorded image. It
asks for confirmation. The app applies missing migrations at startup, so an
older archive runs on the current image. To roll the app back as well, pass
the digest of the older image (the CD run summaries record each one); never
start an older image on a database migrated past it.

```sh
bash deploy/restore.sh "$HOME/qxbao/cestlavie" "$HOME/qxbao/cestlavie/backups/daily-20261129T033000Z.dump"
```

## Inspecting

From a checkout of the deployed commit on the Pi, inspect the services with
the recorded digest and the deployment environment.

```sh
deploy_dir="$HOME/qxbao/cestlavie"
export APP_IMAGE="$(cat "$deploy_dir/image")"
docker compose --env-file "$deploy_dir/.env" -f deploy/compose.yml ps
docker compose --env-file "$deploy_dir/.env" -f deploy/compose.yml logs --tail 80 app
```
