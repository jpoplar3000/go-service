# go-service

[![ci](https://github.com/jpoplar3000/go-service/actions/workflows/ci.yml/badge.svg)](https://github.com/jpoplar3000/go-service/actions/workflows/ci.yml)
[![release](https://img.shields.io/github/v/release/jpoplar3000/go-service)](https://github.com/jpoplar3000/go-service/releases)

A small [twelve-factor](https://12factor.net) HTTP service in Go, packaged as a
distroless container and a Helm chart, and shipped by a reusable GitHub Actions
pipeline. The code is deliberately simple. The repo exists to show how a
service is built, tested, secured, released and deployed.

Part of a three-repo set:

| Repo | Role |
|---|---|
| **go-service** (this repo) | Application, Dockerfile, Helm chart |
| [actions-workflows](https://github.com/jpoplar3000/actions-workflows) | Reusable CI/CD workflows this repo calls |
| [platform-infra](https://github.com/jpoplar3000/platform-infra) | Terraform for GKE, and the Argo CD GitOps config that deploys this service |

## Highlights

- **Twelve-factor config**: everything comes from environment variables, validated at startup.
- **Operable**: structured JSON logs (`log/slog`), Prometheus `/metrics`, separate liveness (`/healthz`) and readiness (`/readyz`) probes.
- **Graceful shutdown**: on `SIGTERM` readiness fails first, the load balancer drains, then in-flight requests finish.
- **Small, hardened image**: about 11 MB, distroless, non-root, read-only root filesystem, all capabilities dropped.
- **Secrets from Vault**: the optional API token is synced from Vault by External Secrets Operator. It never lives in Git.
- **Supply chain**: multi-arch image signed with cosign (keyless), with SBOM and provenance, Trivy-scanned before push.
- **GitOps deploys**: a release opens a PR in platform-infra that pins the image by digest. Merging it deploys, and reverting it rolls back.

## Endpoints

| Method | Path | Description |
|---|---|---|
| GET | `/` | Service name and version |
| GET | `/api/v1/hello?name=` | Greeting. Requires `Authorization: Bearer <token>` when `API_TOKEN` is set |
| GET | `/version` | Build version, commit and date |
| GET | `/healthz` | Liveness |
| GET | `/readyz` | Readiness (fails while shutting down) |
| GET | `/metrics` | Prometheus metrics |

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | Listen port |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |
| `GREETING` | `Hello` | Greeting used by `/api/v1/hello` |
| `API_TOKEN` | _(unset)_ | If set, `/api/v1/*` requires this bearer token |
| `SHUTDOWN_DRAIN` | `5s` | How long readiness fails before the server stops accepting connections |
| `SHUTDOWN_TIMEOUT` | `10s` | Maximum time to finish in-flight requests |

## Local development

Requires Go 1.27, Docker, [kind](https://kind.sigs.k8s.io) and Helm 4.

```sh
make test         # unit tests with -race and coverage
make lint         # golangci-lint + helm lint
make run          # run locally on :8080
make kind-deploy  # build image, load into kind, helm install, helm test
make kind-down    # delete the kind cluster
```

## Pipeline

```mermaid
flowchart LR
  PR[Pull request] --> CI["ci.yml<br/>lint · test · govulncheck<br/>build + Trivy · kind e2e"]
  M[Push to main] --> RP[release-please]
  RP -->|release PR merged| PUB["publish<br/>GHCR · cosign · SBOM"]
  PUB --> PROM["promote<br/>PR to platform-infra"]
  PROM -->|merged| ARGO["Argo CD<br/>syncs kind + GKE"]
```

- [`ci.yml`](.github/workflows/ci.yml) runs on every PR. Nothing is pushed.
- [`release.yml`](.github/workflows/release.yml): commits follow [Conventional Commits](https://www.conventionalcommits.org). release-please keeps a release PR open, and merging it tags `vX.Y.Z`, updates `CHANGELOG.md` and bumps the chart version. The tagged image is published, and a promotion PR is opened in platform-infra.
- The workflows live in [actions-workflows](https://github.com/jpoplar3000/actions-workflows) and are pinned to `@v1`. Third-party actions are pinned by SHA and kept current by Dependabot.

### Deployment (GitOps)

This repo never deploys. The `promote` job opens a PR in [platform-infra](https://github.com/jpoplar3000/platform-infra) that sets the chart revision (the release tag) and `image.digest`. Argo CD deploys whatever is on platform-infra's `main`, so merging that PR is the deployment and reverting it is the rollback. Per-cluster settings, such as hostnames and replicas, live in platform-infra's `gitops/clusters/<cluster>/values/go-service.yaml`.

The job is skipped until a GitHub App can open those PRs:

1. Create a GitHub App with **Contents** and **Pull requests** read/write access, and install it on `platform-infra` only.
2. In this repo, set the variable `GITOPS_APP_CLIENT_ID` and the secret `GITOPS_APP_PRIVATE_KEY`.

## Verifying an image

```sh
cosign verify ghcr.io/jpoplar3000/go-service:<version> \
  --certificate-identity-regexp 'https://github.com/jpoplar3000/actions-workflows/.github/workflows/container.yml@.*' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

## License

[MIT](LICENSE)
