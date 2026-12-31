#!/usr/bin/env python3
"""Decide which CI jobs must run for a change (task W1-PA-5).

Usage: ci_changes.py [BASE_REF]

Prints key=value lines for $GITHUB_OUTPUT:
  go     JSON list of Go modules to lint, test and build
  images JSON list of services whose Docker image must be built
  proto  true when the contracts or the generated files must be checked
  web    true when the web app must be checked
  helm   true when the deploy files need helm lint and helm template
Without a usable BASE_REF every job runs, so a mistake never skips a check.
"""
import json
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
MODULE_PREFIX = "github.com/Tecso-Dev/sarmiz/"
KIT = "libs/go/kit"

# A change to one of these can affect every check.
EVERYTHING = (".github/workflows/ci.yml", "scripts/ci_changes.py")
ALL_GO = ("go.work", "go.work.sum", ".golangci.yml")
PROTO = ("proto/", "libs/go/gen/", "docs/api/openapi.yaml",
         "scripts/build-openapi.py", "scripts/check-openapi.py")
WEB = ("web/", "docs/api/openapi.yaml", ".github/workflows/web.yml")
HELM = ("deploy/",)


def find_modules(root):
    """Return {module dir: set of repository modules it requires}."""
    modules = {}
    for pattern in ("libs/go/*/go.mod", "services/*/go.mod"):
        for gomod in sorted(root.glob(pattern)):
            text = gomod.read_text(encoding="utf-8")
            text = re.sub(r"^module .*$", "", text, flags=re.MULTILINE)
            deps = set(re.findall(re.escape(MODULE_PREFIX) + r"([\w./-]+)", text))
            modules[gomod.parent.relative_to(root).as_posix()] = deps
    return modules


def workspace_modules(root):
    gowork = root / "go.work"
    if not gowork.exists():
        return set()
    return set(re.findall(r"\./([\w./-]+)", gowork.read_text(encoding="utf-8")))


def affected_go(changed, modules):
    if any(f in EVERYTHING or f in ALL_GO for f in changed):
        return set(modules)
    hit = {m for m in modules if any(f.startswith(m + "/") for f in changed)}
    # Event schemas live under proto/, but the kit test measures them, so a
    # schema-only change must still run the kit (and therefore every service).
    if any(f.startswith("proto/events/") for f in changed):
        hit.add(KIT)
    # Every service is built on the shared chassis, so a kit change tests them all.
    if KIT in hit:
        hit |= {m for m in modules if m.startswith("services/")}
    # Follow go.mod requirements until nothing new is added.
    while True:
        more = {m for m, deps in modules.items() if deps & hit} - hit
        if not more:
            return hit
        hit |= more


def image_services(affected, root):
    """Services with a Dockerfile whose image must be rebuilt."""
    return sorted(
        m.split("/", 1)[1]
        for m in affected
        if m.startswith("services/") and (root / m / "Dockerfile").exists()
    )


def plan(changed, root=ROOT):
    """changed is a list of repository paths, or None to run everything."""
    modules = find_modules(root)
    in_workspace = workspace_modules(root)
    if changed is None:
        changed = list(EVERYTHING)
    everything = any(f in EVERYTHING for f in changed)
    affected = affected_go(changed, modules)
    go = [{"dir": m, "gowork": "" if m in in_workspace else "off"}
          for m in sorted(affected)]
    return {
        "go": go,
        "images": image_services(affected, root),
        "proto": everything or any(f.startswith(PROTO) for f in changed),
        "web": everything or any(f.startswith(WEB) for f in changed),
        "helm": everything or any(f.startswith(HELM) for f in changed),
    }


def changed_files(base):
    if not base or set(base) == {"0"}:
        return None
    diff = subprocess.run(
        ["git", "diff", "--name-only", "--no-renames", f"{base}...HEAD"],
        cwd=ROOT, capture_output=True, text=True,
    )
    if diff.returncode:
        print(diff.stderr, file=sys.stderr)
        return None
    return diff.stdout.splitlines()


def main():
    result = plan(changed_files(sys.argv[1] if len(sys.argv) > 1 else ""))
    for key, value in result.items():
        print(f"{key}={json.dumps(value, separators=(',', ':'))}")


if __name__ == "__main__":
    main()
