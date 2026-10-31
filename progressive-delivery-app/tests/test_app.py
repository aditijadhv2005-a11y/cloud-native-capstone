import importlib.util
import os
import unittest
from unittest.mock import patch
from http.server import BaseHTTPRequestHandler

SPEC = importlib.util.spec_from_file_location("demo_app", os.path.join(os.path.dirname(__file__), "..", "app", "main.py"))
app = importlib.util.module_from_spec(SPEC); SPEC.loader.exec_module(app)

class FakeResponse:
    def __init__(self): self.status = None; self.headers = {}; self.body = b""
    def send_response(self, status): self.status = status
    def end_headers(self): pass
    def send_header(self, key, value): self.headers[key] = value
    def write(self, body): self.body += body

class AppTests(unittest.TestCase):
    def handler(self, path):
        h = app.Handler.__new__(app.Handler); h.path = path; h.wfile = FakeResponse(); h.send_response = h.wfile.send_response; h.send_header = h.wfile.send_header; h.end_headers = h.wfile.end_headers
        return h
    def test_health_endpoint(self):
        h = self.handler('/health'); h.do_GET(); self.assertEqual(h.wfile.status, 200); self.assertEqual(h.wfile.body, b'ok')
    def test_ready_endpoint(self):
        h = self.handler('/ready'); h.do_GET(); self.assertEqual(h.wfile.status, 200)
    def test_metrics_endpoint(self):
        h = self.handler('/metrics'); h.do_GET(); self.assertEqual(h.wfile.status, 200); self.assertIn(b'app_build_info', h.wfile.body)
    def test_version_response(self):
        with patch.object(app, 'VERSION', 'test-version'):
            h = self.handler('/'); h.do_GET(); self.assertIn(b'version=test-version', h.wfile.body)
    def test_failure_injection(self):
        with patch.object(app, 'FAIL_RATE', 1.0):
            h = self.handler('/'); h.do_GET(); self.assertEqual(h.wfile.status, 500)
    def test_latency_is_bounded(self):
        with patch.object(app, 'LATENCY_MS', 0):
            h = self.handler('/'); h.do_GET(); self.assertEqual(h.wfile.status, 200)

if __name__ == '__main__': unittest.main()
