"""Koka's default hooks: which test programs the test hook runs, what the
build hook compiles, and what clean removes, through a fake koka that logs
how it was called."""

from __future__ import annotations

import os
import subprocess
import sys
import unittest

HOME = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
sys.path.insert(0, os.path.join(HOME, "tests"))

from test_hecatron import Fixture, write  # noqa: E402

# Logs "<args>" per line, so a test reads exactly what the hook ran.
FAKE = '#!/bin/sh\nprintf "%s\\n" "$*" >>"${KOKA_CALLS}"\n'


class KokaHookTest(Fixture):
    def setUp(self):
        super().setUp()
        self.bin = self.path(".fakebin")
        write(os.path.join(self.bin, "koka"), FAKE, 0o755)
        self.calls = self.path(".calls")
        write(self.calls, "")

    def hook(self, action: str, directory: str = ".", **env) -> subprocess.CompletedProcess:
        os.makedirs(self.path(directory), exist_ok=True)
        environ = {**os.environ, "PATH": self.bin + os.pathsep + os.environ["PATH"], "HECATRON_LANG": "koka",
                   "HECATRON_ROOT": self.root, "HECATRON_HOME": "", "KOKA_CALLS": self.calls, **env}
        return subprocess.run(["bash", os.path.join(HOME, "languages", "koka", "hooks", action + ".sh")],
                              cwd=self.path(directory), env=environ, capture_output=True, text=True,
                              stdin=subprocess.DEVNULL)

    def ran(self, result: subprocess.CompletedProcess, passed: bool = True) -> list[str]:
        self.assertEqual(result.returncode == 0, passed, result.stdout + result.stderr)
        with open(self.calls, encoding="utf-8") as calls:
            return calls.read().splitlines()

    def test_runs_each_test_program_with_koka_e(self):
        for name in ("test_add.kk", "add_test.kk", "test/a.kk", "tests/b.kk"):
            write(self.path(name), "fun main()\n  ()\n")
        write(self.path("add.kk"), "pub fun add(a : int, b : int) : int\n  a + b\n")
        # test/ and tests/ count below this directory too.
        self.assertEqual(self.ran(self.hook("test")),
                         ["-e ./add_test.kk", "-e ./test_add.kk", "-e ./test/a.kk", "-e ./tests/b.kk"])

    def test_a_failing_test_program_fails_the_hook_and_the_rest_still_run(self):
        write(self.path("test_a.kk"), "fun main()\n  ()\n")
        write(self.path("test_b.kk"), "fun main()\n  ()\n")
        write(os.path.join(self.bin, "koka"),
              '#!/bin/sh\nprintf "%s\\n" "$*" >>"${KOKA_CALLS}"\ncase "$2" in ./test_a.kk) exit 1 ;; esac\n', 0o755)
        self.assertEqual(self.ran(self.hook("test"), passed=False), ["-e ./test_a.kk", "-e ./test_b.kk"])

    def test_a_component_with_no_test_program_is_unknown(self):
        write(self.path("add.kk"), "pub fun add(a : int, b : int) : int\n  a + b\n")
        result = self.hook("test")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("no test programs (test*.kk, *_test.kk)", result.stderr)

    def test_builds_main_kk_named_after_the_directory(self):
        write(self.path("pkg", "main.kk"), 'fun main()\n  println("hi")\n')
        self.assertEqual(self.ran(self.hook("build", "pkg")), ["-o pkg main.kk"])

    def test_builds_the_file_holding_main_when_there_is_no_main_kk(self):
        write(self.path("pkg", "add.kk"), "pub fun add(a : int, b : int) : int\n  a + b\n")
        write(self.path("pkg", "app.kk"), 'fun main()\n  println("hi")\n')
        self.assertEqual(self.ran(self.hook("build", "pkg")), ["-o pkg app.kk"])

    def test_a_component_with_no_main_is_unknown(self):
        write(self.path("pkg", "add.kk"), "pub fun add(a : int, b : int) : int\n  a + b\n")
        result = self.hook("build", "pkg")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("no .kk file with a main function", result.stderr)

    def test_clean_removes_the_executable_and_the_compiler_cache(self):
        write(self.path("pkg", "main.kk"), "fun main()\n  ()\n")
        os.makedirs(self.path("pkg", ".koka"))
        result = self.hook("clean", "pkg")
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertIn("+ rm -rf .koka pkg", result.stdout)

    def test_lint_skips_because_koka_has_no_linter(self):
        result = self.hook("lint")
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertIn("Koka has no linter (skipping)", result.stdout)


if __name__ == "__main__":
    unittest.main()
