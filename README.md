# Parental Controls Server

OpenPak's Parental Controls Server.

| | |
| --- | --- |
| Network | Console-neutral; Switch adapter `nx-pctl` |
| Role | Parental-controls core: supervision, restriction profiles, device records, play-time usage, audit |
| Depends on | [`account`](https://github.com/openpak/account), PostgreSQL |
| Image | `ghcr.io/openpak/parental` |
| Licence | AGPL-3.0-only |

## What it serves

| Endpoint | What |
| --- | --- |
| gRPC, port 20171 | Network adapters: supervision, profiles, devices, usage and events |
| HTTP, port 20170 | Website and app: parental-control routes for a signed-in user; `GET /healthz` is open |

## Run

```sh
cp example.env .env   # fill in; secrets as *_FILE
go run ./cmd/parental
```

## Docs

- [Protocol](docs/protocol.md)
- [Deploy](docs/deploy.md)
- [Design](docs/design.md)

## Local testing and contributing

Run the clean-checkout check without owner credentials or production access:

```sh
GOWORK=off go vet ./... && GOWORK=off go test -race ./...
```

Use `example.env` and a throwaway local PostgreSQL for local runs.

- **Quickstart & starter tasks:** [Repository quickstarts](https://docs.openpak.org/contributors/quickstarts/) · [Contributor backlog](https://docs.openpak.org/contributors/backlog/) · [Ports](https://docs.openpak.org/contributors/ports/)
- **Owner & triage:** `core` team · [Issues](https://github.com/openpak/parental/issues) · [CONTRIBUTING.md](https://github.com/openpak/.github/blob/main/CONTRIBUTING.md) · [SECURITY.md](https://github.com/openpak/.github/blob/main/SECURITY.md)

## Licence

AGPL-3.0-only. See [LICENSE](LICENSE).
