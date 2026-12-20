"""Koka's installer, offline: fake curl and mktemp serve a release tarball,
so what it unpacks, links, and makes of a rerun is checked without the
network. Koka publishes no checksum file, so the download isn't checked."""

from __future__ import annotations

import os
import platform
import shutil
import subprocess
import sys
import unittest

HOME = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
sys.path.insert(0, os.path.join(HOME, "tests"))

from test_hecatron import Fixture, write  # noqa: E402

INSTALL = os.path.join(HOME, "languages", "koka", "install.sh")
VERSION = "3.2.9"

# Answers the release's asset list, and serves the tarball for the asset the
# release names (KOKA_NAMED=0: only the list, so the platform's asset must
# come from it).
CURL = """#!/bin/sh
_out=""; _url=""
while [ "$#" -gt 0 ]; do
    case "$1" in
        -o) _out="$2"; shift 2 ;;
        -I | -w) shift 2 ;;
        -*) shift ;;
        *) _url="$1"; shift ;;
    esac
done
case "${_url}" in
    *api.github.com*)
        printf '%s' "{\\"assets\\": [{\\"browser_download_url\\": \\"https://github.com/koka-lang/koka/releases/download/v${KOKA_VERSION}/${KOKA_ASSET}\\"}]}" ;;
    *"/koka-v${KOKA_VERSION}-"*)
        [ "${KOKA_NAMED:-1}" = 1 ] || exit 22
        [ -n "${_out}" ] && cp "${KOKA_TARBALL}" "${_out}" ;;
    *.tar.gz) [ -n "${_out}" ] && cp "${KOKA_TARBALL}" "${_out}" ;;
    *) exit 22 ;;
esac
exit 0
"""

# mktemp -d with the sandbox's TMPDIR, which a bare `mktemp -d` ignores.
MKTEMP = """#!/bin/sh
exec /usr/bin/mktemp -d "${TMPDIR%/}/mkt.XXXXXX" "$@"
"""


def platform_name() -> str:
    """The release asset's platform name for this machine."""
    system = "linux" if sys.platform.startswith("linux") else "macos"
    return f"{system}-{'arm64' if platform.machine() in ('arm64', 'aarch64') else 'x64'}"


class KokaInstallTest(Fixture):
    def setUp(self):
        super().setUp()
        self.bin = self.path(".fakebin")
        self.home = self.path("home")
        self.asset = f"koka-v{VERSION}-{platform_name()}.tar.gz"
        write(os.path.join(self.bin, "curl"), CURL, 0o755)
        write(os.path.join(self.bin, "mktemp"), MKTEMP, 0o755)
        self.tarball = self.path("koka.tar.gz")
        self.release("koka-v" + VERSION, command=True)

    def release(self, top: str, command: bool) -> None:
        """A release tarball whose top directory holds the standard library,
        and bin/koka when the release has a koka command."""
        root = self.path("release", top)
        shutil.rmtree(root, ignore_errors=True)
        write(os.path.join(root, "lib", "std", "core.kk"), "// the standard library\n")
        if command:
            write(os.path.join(root, "bin", "koka"), f'#!/bin/sh\necho "Koka {VERSION}"\n', 0o755)
        subprocess.run(["tar", "-C", self.path("release"), "-czf", self.tarball, top], check=True)

    def install(self, **env: str) -> subprocess.CompletedProcess:
        environ = {**os.environ, "PATH": self.bin + os.pathsep + os.environ["PATH"], "HOME": self.home,
                   "KOKA_VERSION": VERSION, "KOKA_ASSET": self.asset, "KOKA_TARBALL": self.tarball,
                   "HECATRON_LANG": "koka", **env}
        return subprocess.run(["bash", INSTALL], env=environ, capture_output=True, text=True,
                              stdin=subprocess.DEVNULL)

    def installed(self) -> str:
        return os.path.join(self.home, ".local", "share", "hecatron", "toolchains", "koka", VERSION)

    def linked(self) -> bool:
        """Whether hecatron's bin holds a runnable koka."""
        return os.access(os.path.join(self.home, ".local", "share", "hecatron", "bin", "koka"), os.X_OK)

    def test_unpacks_the_release_into_hecatrons_toolchains_and_links_koka(self):
        result = self.install()
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertIn(f"Installing Koka {VERSION} for", result.stdout)
        self.assertTrue(any(path.endswith(os.path.join("lib", "std"))
                            for path, _, _ in os.walk(self.installed())))
        self.assertTrue(self.linked())

    def test_a_rerun_downloads_nothing(self):
        self.assertEqual(self.install().returncode, 0, "the first install")
        write(os.path.join(self.bin, "curl"), '#!/bin/sh\nexit 22\n', 0o755)
        result = self.install()
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertIn("already installed", result.stdout)

    def test_a_release_with_no_koka_command_fails_and_installs_nothing(self):
        self.release("koka-v" + VERSION, command=False)
        result = self.install()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("no koka command", result.stderr)
        self.assertFalse(os.path.exists(self.installed()))

    def test_the_release_is_found_when_its_archive_has_no_top_directory(self):
        root = self.path("flat")
        write(os.path.join(root, "bin", "koka"), f'#!/bin/sh\necho "Koka {VERSION}"\n', 0o755)
        write(os.path.join(root, "lib", "std", "core.kk"), "// the standard library\n")
        subprocess.run(["tar", "-C", root, "-czf", self.tarball, "."], check=True)
        result = self.install()
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertTrue(self.linked())

    def test_an_asset_named_another_way_is_found_in_the_releases_list(self):
        self.asset = f"koka-{VERSION}-{platform_name()}.tar.gz"
        root = self.path("release", "koka-v" + VERSION)
        write(os.path.join(root, "bin", "koka"), f'#!/bin/sh\necho "Koka {VERSION}"\n', 0o755)
        subprocess.run(["tar", "-C", self.path("release"), "-czf", self.tarball, "koka-v" + VERSION], check=True)
        result = self.install(KOKA_NAMED="0")
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertTrue(self.linked())

    def test_no_asset_for_the_platform_fails(self):
        self.asset = f"koka-v{VERSION}-plan9.tar.gz"
        result = self.install(KOKA_NAMED="0")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn(f"No Koka {VERSION} release asset for", result.stderr)


if __name__ == "__main__":
    unittest.main()
