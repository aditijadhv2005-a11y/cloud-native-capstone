# Progressive Delivery GitOps

## Components
- Argo CD: Git is the desired-state source and self-heal/prune are enabled.
- Argo Rollouts: owns canary progression and analysis gates.
- Istio: receives weighted stable/canary traffic configuration.
- Prometheus: provides metrics to analysis; metric instrumentation/scraping must be configured and confirmed before analysis is meaningful.

## Before applying
1. Replace `YOUR_USER` in image/repository references.
2. Create a `kind` cluster and install compatible Istio, Argo Rollouts (including the kubectl plugin), Argo CD, and Prometheus versions.
3. Verify CRDs exist before applying custom resources.
4. Verify Prometheus service DNS and ensure the analysis query returns a numeric result; missing metrics must not promote.
5. Install the Argo CD Application only after pushing the manifests to the referenced Git repository.

## Smoke test
```bash
kubectl apply -f environments/local/namespace.yaml
kubectl apply -f rollouts/services.yaml
kubectl apply -f istio/virtualservice.yaml
kubectl apply -f analysis/analysis-template.yaml
kubectl apply -f rollouts/demo-rollout.yaml
kubectl -n demo argo rollouts get rollout demo-app --watch
```

The manifest tree is a starting point and must be adapted to the installed add-on versions. The sample Prometheus query expects request counters with `app` and `status` labels; the demo app's built-in `/metrics` endpoint only exposes build info. Add verified request instrumentation/exporter before using that analysis template as a release gate.

## Failure and recovery validation
- Healthy candidate: verify canary reaches 100% and rollout becomes healthy.
- Unhealthy candidate: deploy a test image with `FAIL_RATE=1`; verify analysis aborts and stable traffic remains available.
- Latency: deploy a test image with `LATENCY_MS=500`; verify gate blocks promotion.
- Git drift: edit a Git-managed field manually; verify Argo CD self-heals.
- Metrics outage: stop/deny Prometheus access; verify rollout pauses/fails closed.
- Availability: run continuous requests during each rollout and record request totals, errors, and recovery time. Claim zero downtime only if measurements support it.
