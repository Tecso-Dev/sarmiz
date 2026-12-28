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

    def test_flags(self):
        cases = [
            (["services/order/go.mod"], False, False),
            (["proto/buf.yaml"], True, False),
            (["proto/events/sarmiz.order.order.paid.schema.json"], True, False),
            (["docs/api/openapi.yaml"], True, True),
            (["web/package.json"], False, True),
            (None, True, True),
        ]
        for changed, proto, web in cases:
            with self.subTest(changed=changed):
                result = ci_changes.plan(changed, self.root)
                self.assertEqual((result["proto"], result["web"]), (proto, web))

    def test_workspace_flag(self):
        gowork = {m["dir"]: m["gowork"] for m in ci_changes.plan(None, self.root)["go"]}
        self.assertEqual(gowork["services/order"], "")
        self.assertEqual(gowork["libs/go/gen"], "off")


if __name__ == "__main__":
    unittest.main()
