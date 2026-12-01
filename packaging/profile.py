"""Measure the console and an idle reference worker on Linux, without a model server."""

import argparse
import json
import os
from pathlib import Path
import subprocess
import tempfile
import time
from urllib.request import Request, urlopen


def process(pid):
    row = Path(f"/proc/{pid}/stat").read_text().rsplit(") ", 1)[1].split()
    rss = next(line for line in Path(f"/proc/{pid}/status").read_text().splitlines() if line.startswith("VmRSS:"))
    return round((int(row[11]) + int(row[12])) / os.sysconf("SC_CLK_TCK"), 6), int(rss.split()[1])


def worker_pid(parent):
    for path in Path("/proc").iterdir():
        if not path.name.isdecimal():
            continue
        try:
            row = (path / "stat").read_text().rsplit(") ", 1)[1].split()
            if int(row[1]) == parent and b"--worker\0" in (path / "cmdline").read_bytes():
                return path.name
        except (OSError, ValueError, IndexError):
            continue
    raise RuntimeError("The reference worker is not running.")


def profile(exe, duration):
    with tempfile.TemporaryDirectory(prefix="nyra-profile-") as root:
        with subprocess.Popen([str(exe), "--no-browser", "--data-dir", str(Path(root) / "data")],
                              cwd=root, stdout=subprocess.PIPE, text=True) as child:
            line = child.stdout.readline().strip()
            base, token = line.split("available at ", 1)[1].split("/#")

            def request(path, post=False):
                headers = {"Authorization": "Bearer " + token, "Content-Type": "application/json", "Origin": base}
                with urlopen(Request(base + path, data=b"{}" if post else None, headers=headers), timeout=5) as response:
                    return json.load(response)

            try:
                lab = request("/api/demo", True)["id"]
                project = "/api/project/" + lab
                request(project + "/start", True)
                deadline = time.monotonic() + 25
                while time.monotonic() < deadline:
                    view = request(project)
                    if any(task["status"] == "completed" for task in view["tasks"]):
                        break
                    time.sleep(0.25)
                else:
                    raise RuntimeError("Reference project did not complete")
                worker = worker_pid(child.pid)
                before = {"console": process(child.pid), "worker": process(worker)}
                start = time.monotonic()
                overview = request("/api/overview")
                polls = 1
                while time.monotonic() - start < duration:
                    time.sleep(min(4, max(0, duration - (time.monotonic() - start))))
                    request("/api/overview")
                    polls += 1
                elapsed = time.monotonic() - start
                after = {"console": process(child.pid), "worker": process(worker)}
                return {"method": "Linux portable executable, deterministic reference provider, overview polls only",
                        "seconds": round(elapsed, 3), "polls": polls, "cpu": overview["hardware"]["cpu_name"],
                        "cgroup": overview["hardware"]["cgroup"], "processes": {
                            role: {"rss_kib": value[1], "cpu_seconds": round(value[0] - before[role][0], 5)}
                            for role, value in after.items()
                        }}
            finally:
                request("/api/shutdown", True)
                child.wait(timeout=10)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("executable", type=Path)
    parser.add_argument("--seconds", type=float, default=10)
    args = parser.parse_args()
    print(json.dumps(profile(args.executable.resolve(strict=True), args.seconds), indent=2))
