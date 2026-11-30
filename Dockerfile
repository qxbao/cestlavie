# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM node:22-alpine AS web
WORKDIR /src
RUN corepack enable && corepack prepare pnpm@10.28.2 --activate
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

FROM --platform=$BUILDPLATFORM golang:1.26.0-alpine AS server
WORKDIR /src
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
# The binary embeds the built web app and content/ (server/assets/, see make assets).
COPY content/ ./assets/content/
COPY --from=web /src/dist ./assets/web/
ARG TARGETOS TARGETARCH
# fmahash=qn: no fused multiply-add, so the arm64 server replays a Soul to the same bits as the amd64 tests (Makefile).
RUN CGO_ENABLED=0 GOCOMPILEDEBUG=fmahash=qn GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /out/server ./cmd/server

FROM alpine:3.23
WORKDIR /app
ENV ADDR=:8080
COPY --from=server /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=server /out/server /app/server
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["/app/server"]
