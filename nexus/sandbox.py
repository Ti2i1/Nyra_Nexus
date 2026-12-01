"""Run trusted test commands against read-only candidate code on Linux."""

import ctypes
from dataclasses import replace
import os
from pathlib import Path
import shutil
import tempfile

from .platform import require_no_windows_interop
from .process import run


FORBIDDEN_SYSCALLS = (
    "clone", "clone3", "fork", "vfork", "socket", "socketpair", "io_uring_setup",
)
RUNTIME = ("/usr/bin", "/usr/lib", "/usr/lib64", "/lib", "/lib64", "/bin")


def seccomp_filter(stream):
    try:
        lib = ctypes.CDLL("libseccomp.so.2")
    except OSError as exc:
        raise RuntimeError("Sandbox needs libseccomp.so.2") from exc
    lib.seccomp_init.argtypes = [ctypes.c_uint32]
    lib.seccomp_init.restype = ctypes.c_void_p
    lib.seccomp_release.argtypes = [ctypes.c_void_p]
    lib.seccomp_syscall_resolve_name.argtypes = [ctypes.c_char_p]
    lib.seccomp_rule_add.argtypes = [ctypes.c_void_p, ctypes.c_uint32, ctypes.c_int, ctypes.c_uint]
    lib.seccomp_export_bpf.argtypes = [ctypes.c_void_p, ctypes.c_int]
    context = lib.seccomp_init(0x7FFF0000)  # SCMP_ACT_ALLOW
    if not context:
        raise RuntimeError("Cannot initialize seccomp")
    try:
        for name in FORBIDDEN_SYSCALLS:
            number = lib.seccomp_syscall_resolve_name(name.encode())
            if number >= 0 and lib.seccomp_rule_add(context, 0x00050001, number, 0) != 0:  # EPERM
                raise RuntimeError(f"Cannot restrict syscall {name}")
        if lib.seccomp_export_bpf(context, stream.fileno()) != 0:
            raise RuntimeError("Cannot export sandbox policy")
        stream.seek(0)
    finally:
        lib.seccomp_release(context)


class Sandbox:
    def __init__(self, settings):
        self.settings = settings

    def execute(self, checkout):
        require_no_windows_interop()
        bwrap = shutil.which("bwrap", path="/usr/bin:/bin")
        if bwrap is None or not Path("/usr/bin/prlimit").is_file():
            raise RuntimeError("Tests require bubblewrap and prlimit")
        memory = str(self.settings.memory_mib * 1024**2)
        argv = [
            bwrap, "--unshare-all", "--unshare-user", "--disable-userns", "--die-with-parent", "--new-session",
            "--cap-drop", "ALL", "--clearenv", "--setenv", "PATH", "/usr/bin:/bin",
            "--setenv", "HOME", "/tmp", "--setenv", "LANG", "C.UTF-8",
            "--setenv", "PYTHONDONTWRITEBYTECODE", "1",
            "--proc", "/proc", "--dev", "/dev", "--size", str(16 * 1024**2), "--tmpfs", "/tmp",
        ]
        for path in RUNTIME:
            if Path(path).exists():
                argv.extend(("--ro-bind", path, path))
        argv.extend((
            "--ro-bind", str(checkout), "/project",
            "--ro-bind", str(self.settings.checks), "/checks",
            "--chdir", "/project",
        ))
        with tempfile.TemporaryFile() as policy:
            seccomp_filter(policy)
            argv.extend((
                "--seccomp", str(policy.fileno()), "--",
                "/usr/bin/prlimit", f"--as={memory}:{memory}",
                f"--cpu={self.settings.test_seconds}:{self.settings.test_seconds}",
                "--fsize=4194304:4194304", "--core=0:0", "--nofile=64:64", "--",
                *self.settings.test_command,
            ))
            return run(argv, env={"PATH": "/usr/bin:/bin"}, timeout=self.settings.test_seconds,
                       pass_fds=(policy.fileno(),))

    def preflight(self):
        # Use the same launcher and limits with operator-owned input and no candidate code.
        with tempfile.TemporaryDirectory(prefix="nexus-doctor-") as directory:
            root = Path(directory)
            project, checks = root / "project", root / "checks"
            for path in (project, checks):
                path.mkdir()
                (path / "sentinel").write_text("nexus")
            host_pid_ns = os.readlink("/proc/self/ns/pid")
            host_net_ns = os.readlink("/proc/self/ns/net")
            program = f"""
import errno, os, resource, socket
from pathlib import Path

assert os.readlink("/proc/self/ns/pid") != {host_pid_ns!r}, "Shared PID namespace"
assert os.readlink("/proc/self/ns/net") != {host_net_ns!r}, "Shared network namespace"
assert not Path({str(project / "sentinel")!r}).exists(), "Host path is visible"
for directory in ("/project", "/checks"):
    assert Path(directory, "sentinel").read_text() == "nexus", f"Missing mount {{directory}}"
    assert os.statvfs(directory).f_flag & os.ST_RDONLY, f"Writable mount {{directory}}"
tmp = os.statvfs("/tmp")
assert tmp.f_blocks * tmp.f_frsize <= 16 * 1024**2, "Unbounded /tmp"
Path("/tmp/can-write").touch()
for action in (socket.socket, os.fork):
    try:
        action()
    except OSError as error:
        assert error.errno == errno.EPERM, f"Unexpected error for {{action.__name__}}"
    else:
        raise AssertionError("A forbidden syscall was allowed")
for limit, expected in (
    (resource.RLIMIT_AS, {self.settings.memory_mib * 1024**2}),
    (resource.RLIMIT_CPU, {self.settings.test_seconds}),
    (resource.RLIMIT_FSIZE, 4194304),
    (resource.RLIMIT_NOFILE, 64),
    (resource.RLIMIT_CORE, 0),
):
    assert resource.getrlimit(limit) == (expected, expected), f"Incorrect rlimit {{limit}}"
print("sandbox ok")
"""
            probe = replace(self.settings, checks=checks,
                            test_command=("/usr/bin/python3", "-c", program))
            result = Sandbox(probe).execute(project)
        if result.code or result.reason or result.output.strip() != "sandbox ok":
            raise RuntimeError(f"Sandbox preflight failed: {result.reason or result.output.strip()}")
        return result.seconds


def resources():
    status = Path("/proc/self/status").read_text()
    rss = next(line for line in status.splitlines() if line.startswith("VmRSS:")).split()[1]
    result = {"worker_rss_kib": int(rss), "host_load_1m": os.getloadavg()[0]}
    nvidia = shutil.which("nvidia-smi", path="/usr/bin:/bin")
    if nvidia:
        gpu = run([nvidia, "--query-gpu=index,memory.used,memory.total,utilization.gpu",
                   "--format=csv,noheader,nounits"], env={"PATH": "/usr/bin:/bin"},
                  timeout=2, limit=2_000)
        if gpu.code == 0 and not gpu.reason:
            result["gpu_csv_index_used_mib_total_mib_util_pct"] = gpu.output.strip()
    return result
