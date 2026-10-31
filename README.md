# Advanced Cloud-Native Engineering Capstone

Two independently deployable portfolio projects based on the supplied blueprint:

1. `app-lifecycle-operator/` — Go Kubernetes operator managing `ManagedApp` resources.
2. `progressive-delivery-app/` + `progressive-delivery-gitops/` — demo HTTP app and GitOps progressive delivery with Argo CD, Argo Rollouts, Istio, and Prometheus.

## Important scope and verification

This repository is a reproducible implementation baseline, not a claim that it has already run against a live Kubernetes cluster. Local unit tests and static validation are included. Full cluster acceptance tests require Docker, `kubectl`, `kind`, and installation of the pinned/compatible Kubernetes add-ons. Zero downtime must be measured under load and must not be assumed.

## Quick checks

```bash
python3 -m unittest discover -s progressive-delivery-app/tests -v
python3 -m compileall -q progressive-delivery-app/app progressive-delivery-app/tests
python3 scripts/validate_manifests.py
```

For the operator, from `app-lifecycle-operator/` run `go test ./...` after dependencies are available. See each project README for cluster instructions.

## Repositories to publish

The blueprint recommends three repos. This monorepo keeps development convenient; you can split the three top-level project folders into `app-lifecycle-operator`, `progressive-delivery-app`, and `progressive-delivery-gitops` before publishing.
