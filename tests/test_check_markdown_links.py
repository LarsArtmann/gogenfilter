"""Tests for scripts/check-markdown-links.py.

The link checker is a CI quality gate (`.forgejo/workflows/ci.yml`), so its
scan rules are pinned here: which links count, which are skipped, and how
fenced code blocks are ignored.
"""

from __future__ import annotations

import importlib.util
from pathlib import Path
from types import ModuleType

import pytest


def load_link_checker() -> ModuleType:
    """Import the hyphenated script by path (it is not a module name)."""
    script = (
        Path(__file__).resolve().parent.parent / "scripts" / "check-markdown-links.py"
    )
    spec = importlib.util.spec_from_file_location("check_markdown_links", script)
    assert spec is not None
    assert spec.loader is not None
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


checker = load_link_checker()


def write(path: Path, content: str) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(content, encoding="utf-8")


@pytest.fixture()
def project(tmp_path: Path) -> Path:
    write(tmp_path / "docs" / "target.md", "# Target\n")
    write(
        tmp_path / "docs" / "good.md",
        "# Good\n"
        "\n"
        "[sibling](target.md)\n"
        "[anchor](#local-heading)\n"
        "[external](https://example.com/page)\n"
        "[mail](mailto:someone@example.com)\n"
        "[absolute](/guides/anything/)\n"
        '[with title](target.md "a title")\n',
    )
    return tmp_path


def test_valid_links_are_counted_and_none_are_broken(project: Path) -> None:
    total, broken = checker.check_links(project)

    assert total == 2, "only the two relative links are checked"
    assert broken == 0


def test_broken_relative_link_is_reported(project: Path) -> None:
    write(project / "docs" / "bad.md", "[missing](nope.md)\n")

    total, broken = checker.check_links(project)

    assert total == 3
    assert broken == 1


def test_links_inside_fenced_code_blocks_are_ignored(project: Path) -> None:
    write(
        project / "docs" / "fenced.md",
        "```markdown\n[not a link](nope.md)\n```\n\n~~~\n[also not](nope.md)\n~~~\n",
    )

    _, broken = checker.check_links(project)

    assert broken == 0


def test_skip_directories_are_pruned(project: Path) -> None:
    write(project / "node_modules" / "pkg" / "readme.md", "[missing](nope.md)\n")

    _, broken = checker.check_links(project)

    assert broken == 0


def test_main_returns_nonzero_when_a_link_is_broken(project: Path) -> None:
    write(project / "docs" / "bad.md", "[missing](nope.md)\n")

    assert checker.main([str(project)]) == 1


def test_main_returns_zero_when_all_links_resolve(project: Path) -> None:
    assert checker.main([str(project)]) == 0
