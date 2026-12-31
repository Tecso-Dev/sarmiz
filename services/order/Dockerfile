# The order image. The build context is the repository root because the
# service uses the shared Go kit and the generated contract code:
#   docker build -f services/order/Dockerfile -t sarmiz-order .
#
# The same image runs the server and the pre-upgrade migration job: it has
# the goose binary and the migrations under /migrations (deploy/README.md).

FROM golang:1.25-alpine AS build

WORKDIR /src

COPY go.work go.work.sum ./
COPY libs/go/gen ./libs/go/gen
COPY libs/go/kit ./libs/go/kit
COPY services/order ./services/order

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" \
    -o /out/server ./services/order/cmd/server

# Pin goose so the migration job runs the same version everywhere. The build
# tags drop the database drivers we do not use (only postgres is kept); the
# last version that builds with Go 1.25 is v3.27.3.
ARG GOOSE_VERSION=v3.27.3
RUN GOBIN=/out go install \
    -tags 'no_clickhouse no_mssql no_mysql no_sqlite3 no_libsql no_vertica no_ydb' \
    github.com/pressly/goose/v3/cmd/goose@${GOOSE_VERSION}

FROM alpine:3.25

# CA certificates for outgoing HTTPS calls and time zone data for the
# Asia/Tehran business day.
RUN apk add --no-cache ca-certificates tzdata

COPY --from=build /out/server /usr/local/bin/server
COPY --from=build /out/goose /usr/local/bin/goose
COPY --from=build /src/services/order/migrations /migrations

# Numeric user: no shell, no home, not root. Matches the non-root Pod
# security context that lands in W4-PA-2.
USER 65532:65532

EXPOSE 50051 8080

ENTRYPOINT ["/usr/local/bin/server"]
