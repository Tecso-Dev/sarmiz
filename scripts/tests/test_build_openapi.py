"""Unit tests for scripts/build-openapi.py. Run: python3 -m unittest discover -s scripts/tests -v"""
import importlib.util
import json
import pathlib
import tempfile
import unittest

HERE = pathlib.Path(__file__).resolve().parent
SPEC = importlib.util.spec_from_file_location("build_openapi", HERE.parent / "build-openapi.py")
build_openapi = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(build_openapi)

RPC_STATUS = {"type": "string", "enum": ["OK", "ERROR"]}


def write_doc(swagger_dir, rel, info=None, paths=None, definitions=None, tags=None):
    doc = {
        "swagger": "2.0",
        "info": info if info is not None else {"title": "irrelevant", "version": "version not set"},
        "paths": paths or {},
        "definitions": definitions or {},
        "tags": tags or [],
    }
    f = swagger_dir / rel
    f.parent.mkdir(parents=True, exist_ok=True)
    f.write_text(json.dumps(doc), encoding="utf-8")
    return f


class BuildOpenAPITests(unittest.TestCase):
    def test_info_is_the_fixed_metadata_regardless_of_inputs(self):
        with tempfile.TemporaryDirectory() as tmp:
            swagger_dir = pathlib.Path(tmp)
            f = write_doc(swagger_dir, "a/b.swagger.json", paths={"/a": {"get": {}}})
            merged = build_openapi.merge_files([f], swagger_dir=swagger_dir)
        self.assertEqual(merged["info"], {"title": "Sarmiz API", "version": "1.0.0"})

    def test_identical_definitions_from_two_protos_are_deduplicated(self):
        with tempfile.TemporaryDirectory() as tmp:
            swagger_dir = pathlib.Path(tmp)
            f1 = write_doc(swagger_dir, "a/b.swagger.json", definitions={"RpcStatus": RPC_STATUS})
            f2 = write_doc(swagger_dir, "c/d.swagger.json", definitions={"RpcStatus": RPC_STATUS})
            merged = build_openapi.merge_files([f1, f2], swagger_dir=swagger_dir)
        self.assertEqual(merged["definitions"], {"RpcStatus": RPC_STATUS})

    def test_conflicting_definitions_stop_the_build(self):
        with tempfile.TemporaryDirectory() as tmp:
            swagger_dir = pathlib.Path(tmp)
            f1 = write_doc(swagger_dir, "a/b.swagger.json", definitions={"RpcStatus": RPC_STATUS})
            f2 = write_doc(swagger_dir, "c/d.swagger.json", definitions={"RpcStatus": {"type": "string"}})
            with self.assertRaises(SystemExit):
                build_openapi.merge_files([f1, f2], swagger_dir=swagger_dir)

    def test_conflicting_paths_stop_the_build(self):
        with tempfile.TemporaryDirectory() as tmp:
            swagger_dir = pathlib.Path(tmp)
            f1 = write_doc(swagger_dir, "a/b.swagger.json", paths={"/v1/x": {"get": {"operationId": "one"}}})
            f2 = write_doc(swagger_dir, "c/d.swagger.json", paths={"/v1/x": {"get": {"operationId": "two"}}})
            with self.assertRaises(SystemExit):
                build_openapi.merge_files([f1, f2], swagger_dir=swagger_dir)

    def test_tags_merge_and_deduplicate_by_name(self):
        with tempfile.TemporaryDirectory() as tmp:
            swagger_dir = pathlib.Path(tmp)
            f1 = write_doc(swagger_dir, "a/b.swagger.json", tags=[{"name": "Example", "description": "first"}])
            f2 = write_doc(swagger_dir, "c/d.swagger.json", tags=[{"name": "Example", "description": "second"}, {"name": "Other"}])
            merged = build_openapi.merge_files([f1, f2], swagger_dir=swagger_dir)
        names = [tag["name"] for tag in merged["tags"]]
        self.assertEqual(sorted(names), ["Example", "Other"])
        self.assertEqual(next(t for t in merged["tags"] if t["name"] == "Example")["description"], "first")


if __name__ == "__main__":
    unittest.main()
