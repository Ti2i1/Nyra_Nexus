"""Bound command runtime and captured output, including subprocess descendants."""

from dataclasses import dataclass
import os
import selectors
import signal
import subprocess
import tempfile
import time


@dataclass(frozen=True)
class Result:
    code: int
    output: str
    seconds: float
    reason: str = ""


def run(argv, *, cwd=None, env=None, timeout=30, limit=24_000, data=None, pass_fds=()):
    start = time.monotonic()
    output = bytearray()
    reason = ""
    with tempfile.TemporaryFile() as stdin:
        if data is not None:
            stdin.write(data)
            stdin.seek(0)
        with subprocess.Popen(
            argv, cwd=cwd, env=env, stdin=stdin, stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT, start_new_session=True, pass_fds=pass_fds,
        ) as process:
            try:
                with selectors.DefaultSelector() as selector:
                    selector.register(process.stdout, selectors.EVENT_READ)
                    while True:
                        remaining = timeout - (time.monotonic() - start)
                        if remaining <= 0 or not selector.select(remaining):
                            reason = "Zeitlimit"
                            break
                        chunk = os.read(process.stdout.fileno(), 8192)
                        if not chunk:
                            try:
                                process.wait(timeout=max(0, timeout - (time.monotonic() - start)))
                            except subprocess.TimeoutExpired:
                                reason = "Zeitlimit"
                            break
                        output.extend(chunk[:limit - len(output)])
                        if len(chunk) > limit or len(output) >= limit:
                            reason = "Ausgabelimit"
                            break
            finally:
                if process.returncode is None:
                    try:
                        os.killpg(process.pid, signal.SIGKILL)
                    except ProcessLookupError:
                        pass
                    process.wait()
    return Result(process.returncode, output.decode("utf-8", errors="replace"),
                  round(time.monotonic() - start, 3), reason)
