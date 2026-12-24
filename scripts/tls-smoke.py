"""Local integration check with a temporary self-signed certificate and an isolated database."""
import json
import os
from pathlib import Path
import secrets
import ssl
import subprocess
import tempfile
import time
import urllib.request

with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp)
    cert = str(root / "cert.pem")
    key = str(root / "private.pem")
    subprocess.run([os.getenv("OPENSSL", "openssl"), "req", "-x509", "-newkey", "rsa:2048",
                    "-nodes", "-days", "1", "-subj", "/CN=127.0.0.1",
                    "-addext", "subjectAltName=IP:127.0.0.1", "-keyout", key,
                    "-out", cert], check=True, stderr=subprocess.DEVNULL)
    api = secrets.token_hex(24)
    env = dict(os.environ, CF_WORKER_TOKEN=secrets.token_hex(24), CF_MANAGED="1")
    client = urllib.request.build_opener(urllib.request.ProxyHandler({}),
        urllib.request.HTTPSHandler(context=ssl.create_default_context(cafile=cert)))
    children = []
    try:
        for name, settings in [
            ("coordinator", dict(CF_API_TOKEN=api, CF_TLS_CERT=cert, CF_TLS_KEY=key,
                                 CF_DB=str(root / "test.db"))),
            ("worker", dict(CF_TLS_CA=cert))]:
            binary = Path("bin") / (name + (".exe" if os.name == "nt" else ""))
            children.append(subprocess.Popen([str(binary)], env={**env, **settings},
                stdin=subprocess.PIPE, stderr=subprocess.DEVNULL))
        base = "https://127.0.0.1:50880"
        for i in range(80):
            if any(p.poll() is not None for p in children):
                raise RuntimeError("TLS process exited")
            try:
                with client.open(base + "/ready", timeout=1) as response:
                    if response.status == 200:
                        break
            except OSError:
                time.sleep(.15)
        else:
            raise RuntimeError("TLS worker not ready")
        request = urllib.request.Request(base + "/squares?n=10001&parts=1",
            method="POST", headers={"Authorization": "Bearer " + api})
        with client.open(request, timeout=7) as response:
            assert json.load(response)["Verified"]
        print("HTTPS and TLS worker result verified")
    finally:
        for child in children:
            child.stdin.close()
        for child in children:
            try:
                child.wait(timeout=10)
            except subprocess.TimeoutExpired:
                child.kill()
                child.wait()
                raise
