run-server:
    #!/usr/bin/env bash
    set -x
    [ ! -e .venv/bin/activate ] && uv venv
    source .venv/bin/activate
    fastapi --help &>/dev/null || uv pip install -e .
    ORAS_PROXY_REGISTRY=ghcr.io/tulilirockz/optest fastapi dev --host 0.0.0.0

test-curl:
    curl http://localhost:8000/ghcr.io/zirconium-dev/zirconium/usr:latest
