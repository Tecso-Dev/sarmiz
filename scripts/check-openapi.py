#!/usr/bin/env python3
"""Check that the committed generated files match what the protos produce.

Regenerates everything from scratch (buf generate, then scripts/build-openapi.py)
and fails if git sees any change or new file under docs/api/openapi.yaml or
libs/go/gen. Run it before pushing a proto change; W1-PA-5 wires it into CI.
"""
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SWAGGER_DIR = ROOT / "proto" / ".gen" / "openapiv2"
TRACKED = ["docs/api/openapi.yaml", "libs/go/gen"]


def run(cmd, cwd=None):
    print("+ " + " ".join(str(c) for c in cmd), flush=True)
    return subprocess.run([str(c) for c in cmd], cwd=cwd)


def main():
    for tool in ("buf", "npx"):
        if not shutil.which(tool):
            sys.exit(f"{tool} not found on PATH - see the pinned tool versions in proto/README.md")
    if SWAGGER_DIR.exists():
        shutil.rmtree(SWAGGER_DIR)
    if run(["buf", "generate"], cwd=ROOT / "proto").returncode:
        return 1
    if run([sys.executable, ROOT / "scripts" / "build-openapi.py"]).returncode:
        return 1
    status = subprocess.run(
        ["git", "status", "--porcelain", "--", *TRACKED],
        cwd=ROOT,
        capture_output=True,
        text=True,
    )
    if status.stdout.strip():
        print("generated files are stale or missing - regenerate and commit them:")
        print(status.stdout.strip())
        return 1
    print("generated files are up to date")
    return 0


if __name__ == "__main__":
    sys.exit(main())
