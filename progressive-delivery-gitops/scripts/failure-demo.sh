#!/usr/bin/env bash
set -euo pipefail
NS="${NS:-demo}"
echo 'This script is a checklist helper; use a separate test image built with FAIL_RATE=1 for the failure experiment.'
kubectl -n "$NS" argo rollouts get rollout demo-app
kubectl -n "$NS" describe rollout demo-app
kubectl -n "$NS" get pods,svc,virtualservice,analysisrun
