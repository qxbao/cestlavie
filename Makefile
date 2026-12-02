# C'est la vie — two verification gates per ADR 0004.
#   make check       fast: lint + Go/web tests + content linter. Budget 60s, fails above 120s.
#   make check-slow  slow: Postgres integration (testcontainers, needs Docker) and the proof-path balance run, `slow` tag.
#   make content-coverage  write the content coverage report (docs/reports/, not committed; .agents/skills/content-coverage).
#   make balancesim  print the Legacy distributions of the six proof paths (10k Lives each) and the variety measure.
#   make content-release  fail while any card is still a draft (release gate).
#   make approve-all   mark every non-reviewed card as reviewed (human approval).
#   make dev-server  run the server with the dev-only content review API (web: `pnpm dev`, open #/review).
#   make gen         regenerate code from proto (buf) and SQL (sqlc); generated code is committed.
#   make golden      regenerate the golden replay and its fingerprint after an intended content or engine change (ADR 0014).
#   make build       build web + embed it with content/ into one binary (bin/server); `make assets` only does the copy.
#   make world-data  download the raw world-data sources (not committed) and rebuild content/world/.

BUDGET_WARN ?= 60
BUDGET_FAIL ?= 120
# A machine already this busy (CPU %, sampled before the steps start) makes wall time meaningless: an overshoot of
# the hard limit is then reported, not failed. CI runners start idle, so the gate still holds there.
BUDGET_BUSY ?= 50
# The simulation tests allocate a lot against a large loaded bundle; a lazier GC cut the CPU time of the suite by
# about a third. Tests and the tools they start inherit it.
export GOGC ?= 400
# A Life must be the same bits on every platform (the server runs on arm64, tests run on amd64): the compiler may not
# fuse x*y+z into one FMA instruction, which arm64 would otherwise do. The Dockerfile builds with the same setting;
# the transcendental functions come from server/internal/fmath for the same reason.
export GOCOMPILEDEBUG = fmahash=qn
BUF         ?= go run github.com/bufbuild/buf/cmd/buf@v1.75.0

.PHONY: golden balance-gates approve-all polish-todo refine-todo polish-check content-coverage content-release dev-server balancesim check check-slow check-steps web-deps lint lint-go lint-web test test-go-server test-go-tools test-web content-lint gen world-data assets build dev-db dev-db-down

check:
	@busy=$$(sh scripts/cpu-busy.sh); start=$$(date +%s); status=0; \
	$(MAKE) --no-print-directory check-steps || status=$$?; \
	elapsed=$$(( $$(date +%s) - start )); \
	echo "make check: $${elapsed}s (budget $(BUDGET_WARN)s, hard limit $(BUDGET_FAIL)s; CPU $${busy}% busy before it started)"; \
	if [ $$elapsed -gt $(BUDGET_FAIL) ] && [ $$busy -ge $(BUDGET_BUSY) ]; then \
		echo "WARNING: over the hard limit on a machine already $${busy}% busy: not counted, rerun on an idle machine"; \
	elif [ $$elapsed -gt $(BUDGET_FAIL) ]; then \
		echo "ERROR: make check exceeded $(BUDGET_FAIL)s - the test suite is bloated, trim it (ADR 0004)"; exit 1; \
	elif [ $$elapsed -gt $(BUDGET_WARN) ]; then \
		echo "WARNING: make check exceeded the $(BUDGET_WARN)s budget"; \
	fi; \
	exit $$status

# The steps are independent: after web-deps they run side by side (output kept per step), which cuts the
# wall time to about the slowest step instead of the sum.
check-steps: web-deps
	$(MAKE) --no-print-directory -j --output-sync=target lint-go lint-web test-go-server test-go-tools test-web content-lint

# No-op when node_modules is already in sync; makes fresh checkouts work.
web-deps:
	pnpm --dir web install --frozen-lockfile

lint: lint-go lint-web

# golangci-lint holds a lock, so its two runs stay one after the other.
lint-go:
	cd server && golangci-lint run --timeout 10m ./...
	@# math.Exp, Log, Pow… differ in the last bit between amd64 and arm64: the engine and the loader use internal/fmath.
	@if grep -rnE '(^|[^a-z])math\.(Exp|Exp2|Expm1|Log|Log1p|Log2|Log10|Pow|Erf|Erfc|Erfinv|Erfcinv|Sin|Cos|Tan|Atan|Atan2|Sinh|Cosh|Tanh|Cbrt|Hypot|Gamma|Lgamma)\(' \
		server/internal/engine server/content --include='*.go' --exclude='*_test.go'; then \
		echo "use cestlavie/server/internal/fmath instead (the same bits on every platform)"; exit 1; fi
	cd tools && golangci-lint run --timeout 10m ./...
lint-web:
	pnpm --dir web lint

# -count=1: tests read content/ through os.DirFS, which Go's test cache does not track,
# so a cached pass could hide a content change. Uncached runs cost well under a second.
test: test-go-server test-go-tools test-web

test-go-server:
	cd server && go test -count=1 ./...
	cd server && go test -count=1 -tags dev ./cmd/server
# Some probes run make themselves: clear the parent's jobserver flags, or under -j the child make waits forever
# for a job token.
test-go-tools:
	cd tools && env -u MAKEFLAGS -u MFLAGS -u MAKELEVEL go test -count=1 ./...
test-web:
	pnpm --dir web test

content-lint:
	cd tools && go run ./contentlint ../content

# Release gate: content-lint plus every card must be reviewed (never part of make check: all content is draft until a human approves it).
# Guardrail of the voice-polish pass (.agents/skills/vi-voice-polish): only player wording may change.
polish-check:
	cd tools && go run ./polishcheck

# Text units the voice pass has not polished yet (or whose wording changed since): see the ledger.
polish-todo:
	cd tools && go run ./polishcheck -todo

# Text units the literary second pass (.agents/skills/vi-voice-refine) has not refined yet: its own ledger.
refine-todo:
	cd tools && go run ./polishcheck -pass refine -todo

# Coverage report for the content-coverage skill: cards per Territory, period, Pursuit, Occupation, Faith, Realm…
# against each catalog. COVERAGE_LANG=en for English labels.
content-coverage:
	cd tools && go run ./contentcoverage -out-dir ../docs/reports -template ../.agents/skills/content-coverage/assets/report.html -targets ../.agents/skills/content-coverage/assets/targets.yml -lang $(or $(COVERAGE_LANG),vi) ../content

content-release:
	cd tools && go run ./contentlint -release ../content

approve-all:
	cd tools && go run ./contentreview approve-all ../content

# The review API is compiled in only with -tags dev; production builds (make build) never contain it.
dev-server:
	cd server && CONTENT_DIR=../content go run -tags dev ./cmd/server

# -timeout 30m: the slow engine probes take about 4 minutes on 4 cores of a fast machine and more than go test's
# default 10 minutes on a CI runner.
check-slow:
	cd server && go test -tags slow,dev -count=1 -timeout 30m ./...
	cd tools && go test -tags slow -count=1 -timeout 30m ./...

# Balance gates (build tag balance): bulk simulations of the shipped content, with samples big enough to trust.
# Not part of check-slow or CD (they take tens of minutes on a small runner): run after a content wave, and the
# nightly Balance workflow runs them. A failure means retune content, not the gate.
balance-gates:
	cd tools && go test -tags balance -count=1 -timeout 120m ./...

# Searches each golden section's seed again and rewrites testdata/golden.json and golden.sha256; review the diff.
golden:
	cd server && go test -count=1 ./internal/engine -run '^TestGoldenSoulReplay$$' -update

balancesim:
	cd tools && go run ./balancesim -n 10000 ../content

gen:
	$(BUF) generate
	cd server && sqlc generate

# Raw files are pinned by SHA-256 (tools/worlddata/sources.lock) and cached in
# tools/worlddata/.cache (gitignored); the committed tables rebuild byte for byte.
world-data:
	cd tools && go run ./worlddata fetch && go run ./worlddata build

# One self-contained binary: the built web app and content/ are copied into server/assets/ (git-ignored) and
# embedded with go:embed. The .gitkeep placeholders stay, so plain go build/vet work without this step.
assets:
	pnpm --dir web build
	rm -rf server/assets/content/* server/assets/web/*
	cp -r content/. server/assets/content/
	cp -r web/dist/. server/assets/web/

build: assets
	cd server && go build -trimpath -o ../bin/server ./cmd/server

dev-db:
	docker compose up -d --wait postgres

dev-db-down:
	docker compose down
