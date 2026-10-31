"""Small observable HTTP app used to demonstrate progressive delivery."""
import os
import time
from collections import defaultdict
from threading import Lock
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

VERSION = os.getenv("APP_VERSION", "v1")
FAIL_RATE = float(os.getenv("FAIL_RATE", "0"))
LATENCY_MS = int(os.getenv("LATENCY_MS", "0"))
REQUESTS = defaultdict(int)
REQUESTS_LOCK = Lock()

class Handler(BaseHTTPRequestHandler):
    def _respond(self, status, body, content_type="text/plain; charset=utf-8", record=True):
        self.send_response(status)
        self.send_header("Content-Type", content_type)
        self.end_headers()
        self.wfile.write(body)
        if record:
            with REQUESTS_LOCK:
                REQUESTS[(self.path, str(status))] += 1

    def do_GET(self):
        if self.path in ("/health", "/ready"):
            self._respond(200, b"ok")
            return
        if self.path == "/metrics":
            with REQUESTS_LOCK:
                snapshot = dict(REQUESTS)
            lines = [f'app_build_info{{version="{VERSION}"}} 1']
            lines.extend(f'http_requests_total{{app="demo-app",path="{path}",status="{status}"}} {count}' for (path, status), count in sorted(snapshot.items()))
            self._respond(200, ("\n".join(lines) + "\n").encode(), "text/plain; version=0.0.4; charset=utf-8", record=False)
            return
        if LATENCY_MS > 0:
            time.sleep(min(max(LATENCY_MS, 0), 10000) / 1000)
        if FAIL_RATE >= 1.0:
            self._respond(500, b"injected failure\n")
            return
        body = f"version={VERSION}\npath={self.path}\n".encode()
        self._respond(200, body)

    def log_message(self, fmt, *args):
        print('{"level":"info","event":"http_request","client":"%s","message":%r}' % (self.client_address[0], fmt % args), flush=True)

if __name__ == "__main__":
    port = int(os.getenv("PORT", "8080"))
    ThreadingHTTPServer(("0.0.0.0", port), Handler).serve_forever()
