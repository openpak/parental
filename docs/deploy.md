# Deploy: parental

## Run

```sh
cp example.env .env   # fill in; secrets as *_FILE
go run ./cmd/parental
```

Needs Postgres and the account core (gRPC and HTTP). Ports: 20170 HTTP, 20171 gRPC,
20172 reserved (block 20170; not yet in the port plan (https://docs.openpak.org/contributors/ports/)).

## Build

Regenerate the stubs with

    protoc -I proto --go_out=. --go_opt=module=github.com/openpak/parental \
      --go-grpc_out=. --go-grpc_opt=module=github.com/openpak/parental proto/openpak/parental/v1/parental.proto

## Tests

```sh
podman run -d --name openpak-parental-test -e POSTGRES_PASSWORD=test -e POSTGRES_DB=parental_test \
  -p 127.0.0.1:54339:5432 docker.io/library/postgres:16-alpine
PARENTAL_TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:54339/parental_test?sslmode=disable' \
  GOWORK=off go test -race -count=1 ./...
```

The integration tests drop and recreate the `public` schema of that database and run against
a stand-in account core (whoami over HTTP, Identity and Events over bufconn). Without the
variable they skip; the profile validator and key parser tests always run.

## Repository

Module `github.com/openpak/parental`, image `ghcr.io/openpak/parental` (static, scratch,
uid 10001). Release by pushing a `vX.Y.Z` tag (`.github/workflows/release.yml`; tags and
manual dispatch only). The account core's `account` and
`events` contracts come from `github.com/openpak/account-api`.

## Production

Quadlet `openpak-parental.container` (`ghcr.io/openpak/parental:latest`, `AutoUpdate=registry`, pinned IP), database
and role `parental`, everything else from the shared `deploy/.env`: `PARENTAL_DATABASE_URL`, `PARENTAL_INTERNAL_KEY`
(the website), `PARENTAL_BLOB_KEY`, `PARENTAL_CORE_INTERNAL_KEY` and `PARENTAL_ADAPTER_KEYS`
(`switch=`, `wiiu=`, `pakka=`, `website=`). Changing `PARENTAL_BLOB_KEY`: stop the service, run `parental rekey` once with `PARENTAL_BLOB_KEY_OLD` set to the previous key, start the service on the new key. Consumers: nx-share (`NX_PARENTAL_ADDR`, `NX_PARENTAL_KEY`), OpenVerse
(`PN_MIIVERSE_API_PARENTAL_ADDRESS/KEY`), the website (`PARENTAL_GRPC_ADDR`, `PARENTAL_HTTP_URL`, `WEBSITE_PARENTAL_KEY`;
it also gates Pakka and the Discord lookup). nx-pctl still keeps its own file store (`NX_PCTL_BACKEND` unset).

## Process termination

Send `SIGTERM` or `SIGINT` and allow at least ten seconds before forcing a stop.
Allow active requests up to six seconds to finish. Long-lived connections can close at the deadline.
Check the service logs before retrying interrupted writes.
