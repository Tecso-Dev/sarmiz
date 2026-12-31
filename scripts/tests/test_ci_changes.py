import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

import ci_changes  # noqa: E402


class PlanTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        prefix = ci_changes.MODULE_PREFIX
        for module, deps in {
            "libs/go/gen": [],
            "libs/go/kit": [],
            "services/order": [],
            "services/gateway": ["libs/go/gen"],
        }.items():
            path = self.root / module
            path.mkdir(parents=True)
            requires = "".join(f"require {prefix}{d} v0.0.0\n" for d in deps)
            (path / "go.mod").write_text(f"module {prefix}{module}\n{requires}")
        # Only order has a Dockerfile so far: gateway must be skipped by the
        # image job until its own Dockerfile lands with its server code.
        (self.root / "services/order/Dockerfile").write_text("FROM scratch\n")
        (self.root / "go.work").write_text("use (\n\t./libs/go/kit\n\t./services/order\n)\n")

    def modules(self, changed):
        return [m["dir"] for m in ci_changes.plan(changed, self.root)["go"]]

    def test_go_modules(self):
        every = ["libs/go/gen", "libs/go/kit", "services/gateway", "services/order"]
        cases = [
            ("one service", ["services/order/go.mod"], ["services/order"]),
            ("kit", ["libs/go/kit/log/log.go"],
             ["libs/go/kit", "services/gateway", "services/order"]),
            ("dependency", ["libs/go/gen/x.pb.go"], ["libs/go/gen", "services/gateway"]),
            ("workspace", ["go.work"], every),
            ("workflow", [".github/workflows/ci.yml"], every),
            ("unknown base", None, every),
            ("documents only", ["docs/plan.md"], []),
            # The kit schema test lives in libs/go/kit, so an event schema
            # change must run the kit and every service that uses it.
            ("event schema", ["proto/events/sarmiz.order.order.paid.schema.json"],
             ["libs/go/kit", "services/gateway", "services/order"]),
            # A normal contract change runs no Go module: buf checks it.
            ("proto contract", ["proto/sarmiz/order/v1/order.proto"], []),
        ]
        for name, changed, want in cases:
            with self.subTest(name):
                self.assertEqual(self.modules(changed), want)

    def test_images(self):
        cases = [
            ("service with Dockerfile", ["services/order/internal/x.go"], ["order"]),
            ("service without Dockerfile", ["services/gateway/cmd/main.go"], []),
            ("kit reaches every image", ["libs/go/kit/log/log.go"], ["order"]),
            ("Dockerfile only", ["services/order/Dockerfile"], ["order"]),
            ("deploy values only", ["deploy/helm/values/order/staging.yaml"], []),
            ("unknown base", None, ["order"]),
        ]
        for name, changed, want in cases:
            with self.subTest(name):
                result = ci_changes.plan(changed, self.root)
                self.assertEqual(result["images"], want)

    def test_flags(self):
        cases = [
            (["services/order/go.mod"], False, False, False),
            (["proto/buf.yaml"], True, False, False),
            (["proto/events/sarmiz.order.order.paid.schema.json"], True, False, False),
            (["docs/api/openapi.yaml"], True, True, False),
            (["web/package.json"], False, True, False),
            # deploy/ files are checked by helm lint and helm template.
            (["deploy/helm/values/order/staging.yaml"], False, False, True),
            (["deploy/compose/compose.yaml"], False, False, True),
            (["docs/plan.md"], False, False, False),
            (None, True, True, True),
        ]
        for changed, proto, web, helm in cases:
            with self.subTest(changed=changed):
                result = ci_changes.plan(changed, self.root)
                self.assertEqual((result["proto"], result["web"], result["helm"]),
                                 (proto, web, helm))

    def test_workspace_flag(self):
        gowork = {m["dir"]: m["gowork"] for m in ci_changes.plan(None, self.root)["go"]}
        self.assertEqual(gowork["services/order"], "")
        self.assertEqual(gowork["libs/go/gen"], "off")


if __name__ == "__main__":
    unittest.main()
