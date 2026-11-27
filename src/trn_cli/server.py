from __future__ import annotations

import json
import os
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

from .engine import create_engine, translate
from .models import selected_model

HOST = "127.0.0.1"
PORT = int(os.environ.get("TRN_PORT", "47831"))


class Handler(BaseHTTPRequestHandler):
    engine = None
    model_id = selected_model()
    inference_lock = threading.Lock()
    server: ThreadingHTTPServer

    def log_message(self, format: str, *args: object) -> None:
        return

    def _reply(self, status: int, value: dict[str, object]) -> None:
        data = json.dumps(value, ensure_ascii=False).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self) -> None:
        if self.path == "/health":
            self._reply(200, {"ok": True, "model": self.model_id})
        else:
            self._reply(404, {"error": "not found"})

    def do_POST(self) -> None:
        if self.path == "/shutdown":
            self._reply(200, {"ok": True})
            threading.Thread(target=self.server.shutdown, daemon=True).start()
            return
        if self.path != "/translate":
            self._reply(404, {"error": "not found"})
            return
        try:
            length = int(self.headers.get("Content-Length", "0"))
            request = json.loads(self.rfile.read(length))
            with self.inference_lock:
                result, truncations, chunks_processed = translate(
                    self.engine,
                    str(request["text"]),
                    request.get("source"),
                    str(request["target"]),
                )
            self._reply(200, {"translation": result, "truncations": truncations, "chunks": chunks_processed, "model": self.model_id})
        except (ValueError, KeyError, json.JSONDecodeError) as exc:
            self._reply(400, {"error": str(exc)})
        except Exception as exc:
            self._reply(500, {"error": f"翻译失败：{exc}"})


def serve() -> None:
    Handler.model_id = selected_model()
    Handler.engine = create_engine(Handler.model_id)
    server = ThreadingHTTPServer((HOST, PORT), Handler)
    Handler.server = server
    server.serve_forever(poll_interval=0.5)
    server.server_close()


if __name__ == "__main__":
    serve()
