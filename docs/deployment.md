# Deploy to the Raspberry Pi

C'est la vie uses the qxbaov3 deployment pattern. A push to `main` or a manual
dispatch on `main` runs `make check`, `make check-slow`, and
`make content-release`. GitHub Actions then publishes an ARM64 image to
`ghcr.io/qxbao/cestlavie`. The repository's `cestlavie` runner on the Pi deploys
that image by digest to the `production` environment. The workflow uses the
repository's `GITHUB_TOKEN` for GHCR.

Docker Compose serves the built web app, ConnectRPC and OAuth on one origin.
The app listens on the Pi's loopback port 3300. Postgres uses a named volume and
is reachable from the app over the Compose network.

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

From a checkout of the deployed commit on the Pi, inspect the services with
the recorded digest and the deployment environment.

```sh
deploy_dir="$HOME/qxbao/cestlavie"
export APP_IMAGE="$(cat "$deploy_dir/image")"
docker compose --env-file "$deploy_dir/.env" -f deploy/compose.yml ps
docker compose --env-file "$deploy_dir/.env" -f deploy/compose.yml logs --tail 80 app
```
