#!/usr/bin/env python3
"""Loopback-only API for manual testing with the Vite dev server."""

import json
from http.server import BaseHTTPRequestHandler, HTTPServer


class Handler(BaseHTTPRequestHandler):
    def _send_json(self, status, payload):
        body = json.dumps(payload).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        if self.path == "/HideBot/discord/targets":
            self._send_json(
                200,
                [
                    {"id": "main", "label": "Main server", "default": True},
                    {"id": "ops", "label": "Ops channel"},
                ],
            )
            return

        if self.path == "/HideBot/discord/version":
            self._send_json(200, "test")
            return

        self._send_json(404, {"error": "not found"})

    def do_POST(self):
        if self.path != "/HideBot/discord":
            self._send_json(404, {"error": "not found"})
            return

        length = int(self.headers.get("Content-Length", "0"))
        body = self.rfile.read(length)
        post = json.loads(body.decode("utf-8"))
        self._send_json(
            200,
            {
                "targetId": post.get("targetId", "main"),
                "serialNumber": 42,
                "historySaved": True,
            },
        )

    def log_message(self, format, *args):
        return


if __name__ == "__main__":
    HTTPServer(("127.0.0.1", 8082), Handler).serve_forever()
