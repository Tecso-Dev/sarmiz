#!/usr/bin/env python3
"""Build docs/api/openapi.yaml from the generated Swagger 2.0 intermediates.

Run `cd proto && buf generate` first. The grpc-gateway plugin writes one
Swagger 2.0 JSON per proto file under proto/.gen/openapiv2/; this script
merges them into a single document and converts it to OpenAPI 3 YAML with
swagger2openapi (pinned version, run through npx). The document metadata
(title and version) is the fixed INFO constant below, not the per-proto
values. The result is committed and must never be hand-edited.
"""
import json
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SWAGGER_DIR = ROOT / "proto" / ".gen" / "openapiv2"
OUT = ROOT / "docs" / "api" / "openapi.yaml"
CONVERTER = "swagger2openapi@7.0.8"
INFO = {"title": "Sarmiz API", "version": "1.0.0"}


def load_inputs():
    files = sorted(SWAGGER_DIR.rglob("*.swagger.json"))
    if not files:
        sys.exit(
            f"no *.swagger.json under {SWAGGER_DIR.relative_to(ROOT)}/ - "
            "run `cd proto && buf generate` first"
        )
    return files


def merge_files(files, swagger_dir=SWAGGER_DIR):
    paths, path_owner = {}, {}
    schemas, schema_owner = {}, {}
    tags = {}
    for f in files:
        doc = json.loads(f.read_text(encoding="utf-8"))
        rel = f.relative_to(swagger_dir)
        for path, op in doc.get("paths", {}).items():
            if path in paths and paths[path] != op:
                sys.exit(f"path {path} in {rel} differs from the same path in {path_owner[path]}")
            paths.setdefault(path, op)
            path_owner.setdefault(path, rel)
        for name, schema in doc.get("definitions", {}).items():
            if name in schemas and schemas[name] != schema:
                sys.exit(f"definition {name} in {rel} differs from the same definition in {schema_owner[name]}")
            schemas.setdefault(name, schema)
            schema_owner.setdefault(name, rel)
        for tag in doc.get("tags", []):
            tags.setdefault(tag["name"], tag)
    return {
        "swagger": "2.0",
        "info": INFO,
        "tags": list(tags.values()),
        "paths": paths,
        "definitions": schemas,
    }


def convert(merged):
    with tempfile.NamedTemporaryFile("w", suffix=".json", delete=False, encoding="utf-8") as fh:
        json.dump(merged, fh, indent=2, sort_keys=True)
        tmp = fh.name
    try:
        result = subprocess.run(
            ["npx", "--yes", CONVERTER, "-o", str(OUT), tmp],
            capture_output=True,
            text=True,
        )
    finally:
        Path(tmp).unlink(missing_ok=True)
    if result.returncode != 0:
        detail = (result.stderr or result.stdout).strip()
        sys.exit(f"swagger2openapi failed (exit {result.returncode}):\n{detail}")


def main():
    if not shutil.which("npx"):
        sys.exit("npx not found on PATH - install Node.js (the same toolchain as web/)")
    files = load_inputs()
    convert(merge_files(files))
    print(f"wrote {OUT.relative_to(ROOT)} from {len(files)} proto document(s)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
