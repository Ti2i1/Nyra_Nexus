"""Detached worktrees and compare-and-swap integration using operator-owned Git."""

from pathlib import Path
import re
import shutil
import stat

from .config import relative_path
from .process import run


INTEGRATION = "refs/nexus/integration"
WORKTREE_NAME = re.compile(r"task-[1-9][0-9]*-[1-9][0-9]*\Z")
GIT_ENV = {
    "PATH": "/usr/bin:/bin",
    "LANG": "C.UTF-8",
    "GIT_CONFIG_GLOBAL": "/dev/null",
    "GIT_CONFIG_NOSYSTEM": "1",
    "GIT_TERMINAL_PROMPT": "0",
    "GIT_NO_REPLACE_OBJECTS": "1",
    "GIT_LITERAL_PATHSPECS": "1",
    "GIT_AUTHOR_NAME": "Nexus",
    "GIT_AUTHOR_EMAIL": "nexus@localhost",
    "GIT_COMMITTER_NAME": "Nexus",
    "GIT_COMMITTER_EMAIL": "nexus@localhost",
}


class GitError(RuntimeError):
    pass


class Repository:
    def __init__(self, settings):
        self.root = settings.repo
        self.worktrees = settings.state / "worktrees"
        self.base_ref = settings.base_ref
        self.writable = settings.writable

    def command(self, *args, cwd=None, limit=100_000, extra_env=None):
        return run(
            ["/usr/bin/git", "-c", "core.hooksPath=/dev/null", "-c", "commit.gpgSign=false",
             "-c", "core.fsmonitor=false", "-c", "core.fsync=all",
             "-c", "gc.auto=0", "-c", "maintenance.auto=false", *args],
            cwd=cwd or self.root, env=GIT_ENV | (extra_env or {}), timeout=45, limit=limit,
        )

    def git(self, *args, **kwargs):
        result = self.command(*args, **kwargs)
        if result.code or result.reason:
            raise GitError(f"Git {args[0]}: {result.reason or result.output.strip()}")
        return result.output

    def initialize(self):
        bare = self.git("rev-parse", "--is-bare-repository").strip() == "true"
        if not bare and Path(self.git("rev-parse", "--show-toplevel").strip()) != self.root:
            raise GitError("Configure the Git repository root")
        filters = self.command("config", "--name-only", "--get-regexp", r"^filter\.")
        if filters.reason or filters.code != 1:
            raise GitError("The managed repository must not configure external Git filters")
        if self.command("show-ref", "--verify", "--quiet", INTEGRATION).code == 0:
            return
        base = self.git("rev-parse", "--verify", f"{self.base_ref}^{{commit}}").strip()
        result = self.command("update-ref", INTEGRATION, base, "0" * len(base))
        if (result.code or result.reason) and self.command(
            "show-ref", "--verify", "--quiet", INTEGRATION
        ).code != 0:
            raise GitError(f"Cannot initialize integration ref: {result.reason or result.output.strip()}")

    def head(self):
        return self.git("rev-parse", "--verify", f"{INTEGRATION}^{{commit}}").strip()

    def contains(self, sha, *, base=None):
        result = self.command("merge-base", "--is-ancestor", sha, base or self.head())
        if result.reason or result.code not in (0, 1):
            raise GitError(f"Cannot inspect integration history: {result.reason or result.output.strip()}")
        return result.code == 0

    def promote(self, base, sha):
        parents = self.git("rev-list", "--parents", "-n", "1", sha).split()
        if parents != [sha, base]:
            raise GitError("Expected a candidate with exactly the recorded base as parent")
        self.git("update-ref", INTEGRATION, sha, base)

    def checkout_path(self, task):
        return self.worktrees / f"task-{task['id']}-{task['attempts']}"

    def _registered_worktrees(self):
        return {
            Path(entry.removeprefix("worktree "))
            for entry in self.git("worktree", "list", "--porcelain", "-z").split("\0")
            if entry.startswith("worktree ")
        }

    def cleanup(self, path, registered=None):
        if registered is None:
            registered = self._registered_worktrees()
        if path in registered:
            self.git("worktree", "remove", "--force", str(path))
        elif path.is_dir() and not path.is_symlink():
            shutil.rmtree(path)

    def cleanup_all(self):
        registered = self._registered_worktrees()
        on_disk = set(self.worktrees.iterdir()) if self.worktrees.exists() else set()
        for path in registered | on_disk:
            if path.parent == self.worktrees and WORKTREE_NAME.fullmatch(path.name):
                self.cleanup(path, registered)

    def checkout(self, task):
        self.worktrees.mkdir(mode=0o700, exist_ok=True)
        path = self.checkout_path(task)
        self.git("worktree", "add", "--detach", str(path), task["base"])
        return path

    def _allowed(self, path):
        return any(path.is_relative_to(prefix) for prefix in self.writable)

    def sources(self, checkout):
        files = {}
        budget = 30_000
        for line in self.git("ls-files", "-z", cwd=checkout, limit=500_000).split("\0"):
            if not line:
                continue
            try:
                path = relative_path(line)
            except ValueError:
                continue
            target = checkout / path
            if (not self._allowed(path) or not target.resolve().is_relative_to(checkout)
                    or not target.is_file() or target.is_symlink() or target.stat().st_size > 12_000):
                continue
            try:
                content = target.read_bytes().decode("utf-8")
            except UnicodeError:
                continue
            if len(content) > budget:
                continue
            files[line] = content
            budget -= len(content)
            if len(files) == 40:
                break
        return files

    def previous_sources(self, files, base, candidate):
        names = self.git("diff", "--name-only", "--no-renames", "-z", base, candidate,
                         limit=2_000).split("\0")
        paths = {name for name in names if name}
        if not paths.issubset(files):
            return files
        previous = {path: self.git("cat-file", "blob", f"{candidate}:{path}", limit=16_001)
                    for path in sorted(paths)}
        return files | previous

    def candidate(self, checkout, task, files):
        if not isinstance(files, list) or not 1 <= len(files) <= 8:
            raise ValueError("A proposal must contain 1–8 files")
        writes = {}
        total = 0
        for entry in files:
            if not isinstance(entry, dict) or set(entry) != {"path", "content"}:
                raise ValueError("Each file must have path and content")
            path = relative_path(entry["path"])
            target = checkout / path
            if path in writes or not self._allowed(path):
                raise ValueError(f"Duplicate or forbidden file: {path}")
            for component in (target, *target.parents):
                if component == checkout:
                    break
                if component.is_symlink():
                    raise ValueError(f"Symlink in proposed path: {path}")
            if target.exists() and not stat.S_ISREG(target.stat().st_mode):
                raise ValueError(f"Expected a regular file: {path}")
            if not isinstance(entry["content"], str) or "\0" in entry["content"]:
                raise ValueError(f"Expected text content: {path}")
            content = entry["content"].encode()
            total += len(content)
            if len(content) > 16_000 or total > 48_000:
                raise ValueError("File edit budget exceeded")
            writes[path] = content
        for path, content in writes.items():
            target = checkout / path
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(content)
        self.git("add", "--", *map(str, writes), cwd=checkout)
        changed = set(self.git("diff", "--cached", "--name-only", "-z", cwd=checkout).split("\0")) - {""}
        if not changed or not changed.issubset({str(path) for path in writes}):
            raise ValueError("Expected staged changes only to the proposed paths")
        stamp = int(self.git("show", "-s", "--format=%ct", task["base"]).strip()) + 1
        self.git(
            "commit", "--no-verify", "-m", f"Nexus task {task['id']}", cwd=checkout,
            extra_env={"GIT_AUTHOR_DATE": f"@{stamp} +0000", "GIT_COMMITTER_DATE": f"@{stamp} +0000"},
        )
        sha = self.git("rev-parse", "HEAD", cwd=checkout).strip()
        for path in changed:
            blob = self.git("rev-parse", f"{sha}:{path}").strip()
            on_disk = self.git("hash-object", "--no-filters", "--", path, cwd=checkout).strip()
            if blob != on_disk:
                raise GitError(f"Git attributes transformed {path}; remove the filter for writable files")
        return sha

    def diff(self, base, sha, *, limit=96_000):
        return self.git("diff", "--no-ext-diff", "--no-textconv", "--no-color", "--no-renames",
                        "--text", base, sha, limit=limit)
