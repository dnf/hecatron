"""docs/guide/installing-hecatron.md: the paths hct reads and writes, and
HECATRON_NO_UPDATE_CHECK=1, against the code (issue #399)."""

import os
import re
import unittest

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
GUIDE = os.path.join(ROOT, "docs", "guide", "installing-hecatron.md")


def read(path):
    with open(path, encoding="utf-8") as f:
        return f.read()


class InstallingGuidePathsTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.text = read(GUIDE)
        cls.section = cls.text.split("## Paths hecatron reads and writes", 1)[1].split("\n## ", 1)[0]
        # Paragraphs wrap; phrase checks compare with line breaks collapsed.
        cls.flat = " ".join(cls.section.split())

    def test_the_guide_has_the_three_phases_and_the_sandbox_notes(self):
        for heading in ("### Install", "### Running a command", "### The update check",
                        "### In a sandbox or with a read-only home"):
            with self.subTest(heading=heading):
                self.assertIn(heading, self.section)

    def test_install_paths_are_listed(self):
        for path in ("$HECATRON_INSTALL_DIR", "~/.hecatron", ".git/", "bin/.hecatron-go",
                     "bin/.hecatron-go.commit", "/env", "env.fish", "~/.profile", "~/.bashrc",
                     "~/.bash_profile", "~/.bash_login", "~/.zshrc", "~/.zshenv",
                     "~/.config/fish/conf.d/hecatron.fish", "$TMPDIR", "HECATRON_REPO",
                     "releases/download/", "HECATRON_NO_MODIFY_PATH=1"):
            with self.subTest(path=path):
                self.assertIn(path, self.section)

    def test_command_paths_are_listed(self):
        for path in ("$HECATRON_HOME", "bin/hecatron", "VERSION", "libexec/", "languages/",
                     "plugins/hecatron/skills/hecatron/", "docs/agents.md", ".git/HEAD",
                     ".update-check.json", ".skill-installs", "~/.local/share/hecatron",
                     "$XDG_DATA_HOME/hecatron", "~/.cache/hecatron", "$XDG_CACHE_HOME/hecatron",
                     ".hecatron/config.json", ".hecatron/languages/", ".logs/",
                     ".git/hecatron/detected.json", "$TMPDIR", "receipts/", "toolchains/",
                     "corepack-shims/", "downloads/"):
            with self.subTest(path=path):
                self.assertIn(path, self.section)

    def test_installation_root_column_marks_under_and_outside_paths(self):
        rows = {line.split("|")[1].strip(): line for line in self.section.splitlines()
                if line.startswith("| ")}
        def marked(path):
            row = next(line for cell, line in rows.items() if path in cell)
            return row.rstrip().endswith("| Yes |")
        self.assertTrue(marked("$HECATRON_INSTALL_DIR"), "the installation directory is under the root")
        self.assertTrue(marked("$HECATRON_HOME/.update-check.json"), "the update cache is under the root")
        self.assertFalse(marked("~/.local/share/hecatron"), "the data directory is outside the root")
        self.assertFalse(marked("~/.profile"), "shell startup files are outside the root")
        self.assertFalse(marked("~/.cache/hecatron"), "the cache directory is outside the root")

    def test_the_update_check_section_matches_the_code(self):
        for fact in ("24 hours", "10-second", "HECATRON_UPDATE_URL",
                     "https://api.github.com/repos/dnf/hecatron", "GITHUB_TOKEN", "_update-check"):
            with self.subTest(fact=fact):
                self.assertIn(fact, self.flat)
        for path, expected in (
                ("internal/selfupdate/cache.go", 'CacheFile = ".update-check.json"'),
                ("internal/selfupdate/cache.go", "CheckInterval = 24 * time.Hour"),
                ("cmd/hecatron/skill.go", 'skillRecord = ".skill-installs"'),
                ("internal/selfupdate/notice.go",
                 'getenv("CI") == "" && getenv("HECATRON_NO_UPDATE_CHECK") != "1"')):
            with self.subTest(path=path):
                self.assertIn(expected, read(os.path.join(ROOT, path)))

    def test_no_update_check_switch_is_stated_as_automatic_only(self):
        for phrase in ("HECATRON_NO_UPDATE_CHECK=1", "stops the automatic check entirely",
                       "the check does not read or write `.update-check.json`",
                       "It does not stop every write to the installation or every update request",
                       "hct self update --check", "__pycache__", "PYTHONDONTWRITEBYTECODE=1",
                       "`CI` set also stops the automatic check", "no other switch or config key"):
            with self.subTest(phrase=phrase):
                self.assertIn(phrase, self.flat)

    def test_no_second_update_check_switch_is_named(self):
        self.assertNotIn("HECATRON_UPDATE_CHECK", self.text)
        self.assertIsNone(re.search(r"\bno-update-check\b", self.text))

    def test_sandbox_notes_name_the_root_in_full(self):
        sandbox = self.section.split("### In a sandbox or with a read-only home", 1)[1]
        sandbox = " ".join(sandbox.split())
        for phrase in ("in full, not only `bin/`", "`VERSION`", "`libexec/`", "`languages/`",
                       "`.git/HEAD`", "`$TMPDIR`", "read-only", "parent directory writable"):
            with self.subTest(phrase=phrase):
                self.assertIn(phrase, sandbox)


if __name__ == "__main__":
    unittest.main()
