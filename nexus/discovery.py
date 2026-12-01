"""Platform and local inference discovery. No provider requests leave the local host."""

import csv
import ctypes
import json
import os
from pathlib import Path
import platform
import shutil
import subprocess
import sys
import time
from urllib.error import URLError
from urllib.request import HTTPRedirectHandler, ProxyHandler, Request, build_opener

from .config import local_url
from .hardware import Memory, cgroup_limits, cgroup_scope, fields


LOCAL_ENDPOINTS = {
    "llama.cpp / compatible": "http://127.0.0.1:8080/v1",
    "Atomic Chat": "http://127.0.0.1:1337/v1",
    "Ollama": "http://127.0.0.1:11434/v1",
    "LM Studio": "http://127.0.0.1:1234/v1",
}


class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


def models(base_url, key_env=None):
    url = local_url(base_url)
    headers = {"Accept": "application/json"}
    if key_env and (key := os.environ.get(key_env)):
        headers["Authorization"] = "Bearer " + key
    try:
        stub = build_opener(NoRedirect(), ProxyHandler({}))
        with stub.open(Request(url + "/models", headers=headers), timeout=0.65) as result:
            raw = result.read(131073)
        if len(raw) > 131072:
            raise ValueError("model listing exceeded size limit")
        objects = json.loads(raw)["data"][:120]
        return sorted({record["id"][:120] for record in objects
                       if isinstance(record, dict) and isinstance(record.get("id"), str)})
    except (OSError, URLError, ValueError, TypeError, KeyError) as error:
        raise ValueError("Model list unavailable. Check that the local server exposes /v1/models.") from error


def discover_models():
    available = []
    for name, url in LOCAL_ENDPOINTS.items():
        try:
            available.append({"name": name, "url": url, "models": models(url)})
        except ValueError:
            continue
    return available


def tools():
    names = ("git", "bwrap", "prlimit", "llama-server", "llama-bench", "ollama", "codex", "wsl")
    result = {name: shutil.which(name) for name in names}
    if sys.platform == "linux":
        try:
            ctypes.CDLL("libseccomp.so.2")
            result["libseccomp"] = "available"
        except OSError:
            result["libseccomp"] = None
    return result


def processor_name():
    if sys.platform == "win32":
        try:
            import winreg
            with winreg.OpenKey(winreg.HKEY_LOCAL_MACHINE, r"HARDWARE\DESCRIPTION\System\CentralProcessor\0") as key:
                return winreg.QueryValueEx(key, "ProcessorNameString")[0].strip()
        except OSError:
            pass
    return fields(Path("/proc/cpuinfo")).get("model name") or platform.processor() or platform.machine()


def cpu_times():
    if sys.platform == "win32":
        idle, kernel, user = (ctypes.c_ulonglong() for _ in range(3))
        if ctypes.WinDLL("kernel32").GetSystemTimes(ctypes.byref(idle), ctypes.byref(kernel), ctypes.byref(user)):
            return kernel.value + user.value, idle.value
    if sys.platform == "linux":
        try:
            times = [int(value) for value in Path("/proc/stat").read_text().splitlines()[0].split()[1:9]]
            return sum(times), times[3] + times[4]
        except (OSError, ValueError, IndexError):
            pass
    return None


def gpu_metrics():
    smi = shutil.which("nvidia-smi")
    if not smi:
        return []
    try:
        result = subprocess.run(
            [smi, "--query-gpu=index,name,memory.total,memory.used,utilization.gpu",
             "--format=csv,noheader,nounits"], capture_output=True, text=True, timeout=1.5, check=True,
            creationflags=getattr(subprocess, "CREATE_NO_WINDOW", 0) if os.name == "nt" else 0,
        )
        return [{"index": int(index), "name": name, **{
            key: int(value) if value.isdecimal() else None
            for key, value in (("total_mib", total), ("used_mib", used), ("utilization", utilization))
        }} for index, name, total, used, utilization in csv.reader(result.stdout.splitlines(), skipinitialspace=True)]
    except (OSError, ValueError, subprocess.SubprocessError):
        return []


class Telemetry:
    def __init__(self):
        self.memory = Memory()
        self.processor = processor_name()
        self.previous_cpu = cpu_times()
        self.sample_time = 0
        self.sample = {}

    def read(self):
        now = time.monotonic()
        if now - self.sample_time < 5 and self.sample:
            return self.sample
        current = cpu_times()
        busy = None
        if current and self.previous_cpu:
            total = current[0] - self.previous_cpu[0]
            idle = current[1] - self.previous_cpu[1]
            if total > 0:
                busy = round(max(0, min(1, (total - idle) / total)) * 100, 1)
        self.previous_cpu = current
        total, available = self.memory.host()
        self.sample = {
            "cpu_name": self.processor, "threads": os.cpu_count(), "cpu_percent": busy,
            "ram_total_kib": total, "ram_available_kib": available,
            "console_rss_kib": self.memory.process(os.getpid())[0], "gpus": gpu_metrics(),
            "cgroup": cgroup_limits(cgroup_scope()) if sys.platform == "linux" else {},
            "platform": platform.platform(),
        }
        self.sample_time = now
        return self.sample
