# syntax=docker/dockerfile:1

# ------------------------------------------------------------------ build
FROM golang:1.26-alpine AS build

WORKDIR /src

# Dependencies first, in their own layer: go.mod and go.sum change far less
# often than the source, so this download is cached across most builds.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

# CGO off makes the binary static, which is what lets the runtime stage be a
# bare Alpine with no libc to match. -s -w drop the symbol table and DWARF
# debug info — roughly a third of the binary, and useless in a container you
# would debug with logs and pprof rather than gdb.
# -trimpath keeps build-host paths out of the binary, so the same source
# produces the same bytes on a laptop and on a CI runner.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build \
      -trimpath -ldflags='-s -w' \
      -o /out/api ./cmd/api

# Goose ships as its own command, and `go install` at a pinned version keeps it
# out of this module's dependency graph.
#
# The build tags matter more than they look: goose's CLI links a driver for
# every database it supports, and this project uses exactly one. Excluding the
# rest takes the binary from ~36 MB to a fraction of that, losing nothing.
#
# The version MUST match github.com/pressly/goose/v3 in go.mod. A migration
# runner that disagrees with the library the application was built against is a
# subtle way to corrupt a schema.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go install \
      -trimpath -ldflags='-s -w' \
      -tags='no_mysql no_sqlite3 no_clickhouse no_mssql no_vertica no_ydb no_libsql no_duckdb' \
      github.com/pressly/goose/v3/cmd/goose@v3.27.3

# ---------------------------------------------------------------- runtime
# Alpine rather than distroless or scratch, for two concrete reasons: busybox
# provides the `wget` the compose healthcheck calls, and a shell makes a
# 3am exec into a misbehaving container possible. It costs about 8 MB over
# distroless/static, which is not the part of this image worth optimising.
FROM alpine:3.22 AS runtime

# ca-certificates: the API calls the DashScope endpoint over HTTPS and would
# otherwise fail certificate verification with a confusing error.
# tzdata: SESSION_TTL and scheduling arithmetic should not silently assume UTC
# is the only zone that exists.
RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -u 10001 preloved

COPY --from=build /out/api        /usr/local/bin/api
COPY --from=build /go/bin/goose   /usr/local/bin/goose
COPY --from=build /src/migrations /app/migrations

# Runs unprivileged. The bind-mounted media and verification directories on the
# host must therefore be owned by this UID — Ansible's `app` role does that.
USER 10001:10001

EXPOSE 8080

# CMD, deliberately not ENTRYPOINT. The compose `migrate` service overrides the
# command to run goose against the same image; an ENTRYPOINT would turn that
# into arguments passed to the API binary instead.
CMD ["api"]
