# mimir-oci (tnoff fork of grafana/mimir)

Fork of [grafana/mimir](https://github.com/grafana/mimir) that writes blocks to Oracle Object Storage with the pod's
federated identity, so Mimir needs no `rclone serve s3` gateway sidecar. Tracked in
[tnoff/docker-apps#1945](https://github.com/tnoff/docker-apps/issues/1945). The live Mimir is the `mimir`
component in `tnoff/docker-apps`; this repo builds the image it runs.

## What differs from upstream

- `main` is the release tag we run (`mimir-3.2.7`) plus our commits, not upstream `main`.
- An `oci` bucket backend (`pkg/storage/bucket/oci`) with `provider` (default `resource-principal`, which reads
  `OCI_RESOURCE_PRINCIPAL_*` from the environment and re-reads the token file as it nears expiry, so the pod's
  `rpst` sidecar can rotate it), `bucket_name`, `region` and an optional `namespace` that skips the namespace
  lookup. It is registered next to the other backends in `pkg/storage/bucket/client.go`, so it works for blocks,
  ruler and alertmanager storage alike; Mimir's check that those do not share a bucket covers it too.
- `go.mod` replaces `thanos-io/objstore` with the [objstore](../objstore) fork's `mimir-base` branch, which is the
  upstream commit Mimir pins plus the OCI provider changes. `vendor/` carries the OCI SDK.
- `cmd/mimir/Dockerfile.fork` builds the image from source. Upstream's Dockerfile copies a binary built outside the
  image, which the CD here does not do.

## Image

Pushed to the public `mimir-oci` OCIR repository by `cd.yml` on a push to `main` that changes an image input (or by
a manual run), as `latest` plus an immutable short-sha tag, arm64 only (the cluster is OKE Ampere A1). The cluster
pins the sha through `images/kustomization.yaml` in docker-apps, because its image policy rejects `latest`. The `trigger-bump`
job in `cd.yml` then dispatches `bump-image-pin` to docker-apps, which opens the pin PR (`bump/<source>-<sha>`, source
`mimir-oci`); merge it to deploy. A dispatch that fails does not fail the run, so if no PR appears, bump `newTag` by hand.

## Taking upstream

`.fork-base` holds the upstream release tag `main` is built on, and `main` is that tag plus our commits, so taking
upstream is a rebase of ours. The weekly **upstream watch** (`scheduled.yml`, job `Check upstream`) fails, and so
pings Discord through `notify-failure.yml`, when upstream has a newer patch release in our line (`mimir-3.2.x`) or a
newer release line. Its summary lists the files both sides changed, which is where conflicts will be. Run it by
hand with `gh workflow run scheduled.yml -R tnoff/mimir -f upstream_watch=true`.

```bash
git remote add upstream https://github.com/grafana/mimir.git   # once
git fetch upstream --tags
git checkout -b rebase-mimir-3.2.8 main
git rebase --onto mimir-3.2.8 "$(cat .fork-base)" rebase-mimir-3.2.8
echo mimir-3.2.8 > .fork-base && git commit -am "chore: rebase onto upstream mimir-3.2.8"
```

Then regenerate `vendor/` (`go mod vendor`) and the generated reference files (`make BUILD_IN_CONTAINER=false doc`),
set `GO_VERSION` in `cmd/mimir/Dockerfile.fork` to the `go` line of the new `go.mod` (the image's `GOTOOLCHAIN=local` refuses an older Go, which failed the build for 3.2.8),
re-run `go test ./pkg/storage/bucket/... ./cmd/mimir/`, and open a PR into `main`. Merge it with **rebase or
squash**: it is our commits only, so there is no upstream history to keep. The image builds on the merge. If
upstream's `go.mod` moves its pinned `thanos-io/objstore` commit, rebase the objstore fork's `mimir-base` branch onto
it first.

## CI

`ci.yml` builds `cmd/mimir`, runs the `pkg/storage/bucket` tests and the `cmd/mimir` help-text test. A PR that changes
only prose (root `*.md`, `docs/`, `fork-techdocs/`, `catalog-info.yaml`, `renovate.json`, `CODEOWNERS`, `.fork-base`)
skips the build; the secret scan always runs. `CI result` is the one required check. Upstream's own workflows (about
twenty, for a large team) are removed.

## Ownership

`.github/CODEOWNERS` is `* @tnoff`. Upstream's own `CODEOWNERS` at the repo root names Grafana teams, which do not
exist here; GitHub reads `.github/CODEOWNERS` first, so the upstream file is left alone and a rebase does not
conflict on it.

## Renovate

`renovate.json` manages only the workflow pins. Go modules and `vendor/` are not managed: bumping them here would
make the fork something upstream never released. Nothing automerges. Upstream's `renovate.json5` is removed.
