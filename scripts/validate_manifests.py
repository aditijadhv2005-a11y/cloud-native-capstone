#!/usr/bin/env python3
"""Syntax-check YAML documents using PyYAML; not a Kubernetes schema validator."""
from pathlib import Path
import sys
try:
    import yaml
except ImportError:
    print('PyYAML missing: install with python -m pip install pyyaml', file=sys.stderr)
    sys.exit(2)
root = Path(__file__).resolve().parents[1]
files = sorted(root.rglob('*.yaml')) + sorted(root.rglob('*.yml'))
errors = []
for path in files:
    try:
        list(yaml.safe_load_all(path.read_text(encoding='utf-8')))
    except Exception as exc:
        errors.append((path.relative_to(root), str(exc)))
if errors:
    for path, err in errors: print(f'FAIL {path}: {err}')
    sys.exit(1)
print(f'PASS: YAML syntax valid for {len(files)} files (Kubernetes CRD/schema compatibility not checked).')
