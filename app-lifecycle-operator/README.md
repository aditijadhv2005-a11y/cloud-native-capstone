# AppLifecycle Operator

A Go/controller-runtime starter implementing a `ManagedApp` custom resource and a reconciler for an owned Deployment and ClusterIP Service. The reconciler uses create-or-update, owner references, status conditions, and a non-root/read-only container security context.

## Prerequisites
Go 1.23+, Docker, kubectl, kind, and controller-gen (for regeneration).

## Run checks
```bash
gofmt -w api internal
go test ./...
go vet ./...
```

## Build the controller scaffold
This source intentionally keeps generated Kubebuilder manager wiring separate from API/controller logic. For a complete runnable manager, initialize a Kubebuilder project using the module path in `go.mod`, then copy `api/v1alpha1` and `internal/controller` into the generated project, add the reconciler to `cmd/main.go`, and regenerate manifests with `make manifests`. Replace `REPLACE_WITH_YOUR_GITHUB` in `go.mod` and imports before publishing.

## Apply sample
After building/installing the manager image and CRD in your cluster:
```bash
kubectl apply -f config/crd/managedapp.yaml
kubectl apply -f config/samples/managedapp.yaml
kubectl get managedapp,deploy,svc
kubectl describe managedapp hello-managed
```

## Known hardening work before production
- Generate deep-copy code and CRDs with pinned controller-gen/Kubebuilder versions rather than hand-maintaining generated artifacts.
- Add envtest and kind E2E tests; add RBAC markers/manifests and manager entrypoint.
- Add validation for image reference, resource bounds, health probes, and update policy.
- Add explicit status conflict retry and tests for deletion, drift correction, scaling, image change, invalid spec, and leader election.
- Add health/metrics endpoints and secure deployment packaging.

This repo must not be described as production-ready until those gates pass.
