# Progressive Delivery Demo App

Tiny standard-library HTTP service exposing `/`, `/health`, `/ready`, and `/metrics`. Set `APP_VERSION=v2` to simulate a new version, `FAIL_RATE=1` to make normal requests return HTTP 500, and `LATENCY_MS=500` to inject delay. The failure knobs are for controlled local demonstrations only.

```bash
python3 -m unittest discover -s tests -v
APP_VERSION=v1 python app/main.py
curl -i localhost:8080/health
```

Build: `docker build -t ghcr.io/YOUR_USER/progressive-delivery-app:v1 .`
