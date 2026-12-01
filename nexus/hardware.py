"""Reproducible llama-bench profiles on native Windows and Linux."""

import argparse
import csv
import ctypes
from datetime import datetime, timezone
import hashlib
from itertools import product
import json
import math
import os
from pathlib import Path
import platform
import re
import shutil
import statistics
import subprocess
import tempfile
import time


def fields(path):
    try:
        return {key.strip(): value.strip() for key, value in
                (line.split(":", 1) for line in path.read_text().splitlines() if ":" in line)}
    except OSError:
        return {}


def kib(values, key):
    value = values.get(key)
    return int(value.split()[0]) if value else None


class Memory:
    def __init__(self):
        if os.name == "nt":
            from ctypes import wintypes as w

            class Status(ctypes.Structure):
                _fields_ = [("length", w.DWORD), ("load", w.DWORD)] + [
                    (name, ctypes.c_ulonglong) for name in
                    ("total", "available", "page", "page_available", "virtual",
                     "virtual_available", "extended_available")
                ]

            class Counters(ctypes.Structure):
                _fields_ = [("length", w.DWORD), ("page_faults", w.DWORD)] + [
                    (name, ctypes.c_size_t) for name in
                    ("peak", "current", "peak_paged", "paged", "peak_nonpaged",
                     "nonpaged", "pagefile", "peak_pagefile")
                ]

            self.status, self.counters = Status, Counters
            kernel = ctypes.WinDLL("kernel32", use_last_error=True)
            self.global_status = kernel.GlobalMemoryStatusEx
            self.global_status.argtypes = [ctypes.POINTER(Status)]
            self.open_process = kernel.OpenProcess
            self.open_process.argtypes = [w.DWORD, w.BOOL, w.DWORD]
            self.open_process.restype = w.HANDLE
            self.close_handle = kernel.CloseHandle
            self.close_handle.argtypes = [w.HANDLE]
            self.process_info = kernel.K32GetProcessMemoryInfo
            self.process_info.argtypes = [w.HANDLE, ctypes.POINTER(Counters), w.DWORD]

    def host(self):
        if os.name == "nt":
            status = self.status()
            status.length = ctypes.sizeof(status)
            if self.global_status(ctypes.byref(status)):
                return status.total // 1024, status.available // 1024
            return None, None
        values = fields(Path("/proc/meminfo"))
        return kib(values, "MemTotal"), kib(values, "MemAvailable")

    def process(self, pid):
        if os.name == "nt":
            handle = self.open_process(0x0410, False, pid)  # QUERY_INFORMATION | VM_READ
            if handle:
                try:
                    counters = self.counters()
                    counters.length = ctypes.sizeof(counters)
                    if self.process_info(handle, ctypes.byref(counters), counters.length):
                        return counters.current // 1024, counters.peak // 1024
                finally:
                    self.close_handle(handle)
            return None, None
        values = fields(Path(f"/proc/{pid}/status"))
        return kib(values, "VmRSS"), kib(values, "VmHWM")


def cgroup_scope():
    base = Path("/sys/fs/cgroup")
    # /proc/self/cgroup may contain a relative scope inside the mounted cgroup v2 hierarchy.
    try:
        for line in Path("/proc/self/cgroup").read_text().splitlines():
            if line.startswith("0::"):
                candidate = base / line[3:].lstrip("/")
                if (candidate / "memory.max").is_file():
                    base = candidate
    except OSError:
        pass
    return base


def cgroup_limits(scope):
    values = {}
    for name in ("cpu.max", "memory.max", "cpuset.cpus.effective"):
        try:
            values[name] = (scope / name).read_text().strip()
        except OSError:
            pass
    return values


def gpu_snapshot(smi):
    if not smi:
        return []
    try:
        result = subprocess.run(
            [smi, "--query-gpu=index,name,driver_version,memory.total,memory.used",
             "--format=csv,noheader,nounits"],
            check=True, capture_output=True, text=True, timeout=2,
        )
        return [
            {"index": int(index), "name": name, "driver": driver, "total_mib": int(total),
             "used_mib": int(used) if used.isdecimal() else None}
            for index, name, driver, total, used in csv.reader(result.stdout.splitlines(), skipinitialspace=True)
        ]
    except (OSError, ValueError, subprocess.SubprocessError):
        return []


def model_files(model):
    split = re.fullmatch(r"(.+)-(\d{5})-of-(\d{5})\.gguf", model.name, re.IGNORECASE)
    paths = [model]
    if split:
        prefix, index, total = split.groups()
        if int(index) != 1 or not 1 <= int(total) <= 100:
            raise ValueError("Pass the first shard of a GGUF with at most 100 shards")
        paths = [model.with_name(f"{prefix}-{i:05d}-of-{total}{model.suffix}")
                 for i in range(1, int(total) + 1)]
    result = []
    for path in paths:
        with path.open("rb") as stream:
            digest = hashlib.file_digest(stream, "sha256").hexdigest()
        result.append({"name": path.name, "bytes": path.stat().st_size, "sha256": digest})
    return result


def summarize(rows, prompt, generation, depth, repetitions):
    summaries = []
    for pp, tg in [(prompt, 0), (0, generation)]:
        matches = [row for row in rows
                   if (row["n_prompt"], row["n_gen"], row["n_depth"]) == (pp, tg, depth)]
        if len(matches) != 1:
            raise ValueError(f"Expected exactly one llama-bench row for pp={pp}, tg={tg}, depth={depth}")
        row = matches[0]
        samples = row["samples_ts"]
        if len(samples) != repetitions or any(not math.isfinite(rate) or rate <= 0 for rate in samples):
            raise ValueError("llama-bench returned missing or invalid rate samples")
        summaries.append({
            "median_tokens_per_second": statistics.median(samples),
            "average_tokens_per_second": row["avg_ts"],
            "stddev_tokens_per_second": row["stddev_ts"],
        })
    return dict(zip(("prompt_processing", "generation"), summaries))


def cgroup_usage(scope):
    try:
        return int((scope / "memory.current").read_text())
    except OSError:
        return None


def invalid_json_number(value):
    raise ValueError(f"llama-bench returned non-finite JSON number {value}")


def gpu_placement(rows, log):
    assignments = {}
    for layer, device in re.findall(r"layer\s+(\d+) assigned to device (.+?), is_swa =", log):
        assignments.setdefault(device, set()).add(int(layer))
    # llama.cpp b12870 can log "offloaded N/... layers" with a CPU-only build.
    # Check device enumeration and per-layer placement, independent of nvidia-smi.
    confirmed = bool(rows and all(row.get("gpu_info") for row in rows)
                     and any(device != "CPU" for device in assignments))
    return {device: len(indices) for device, indices in sorted(assignments.items())}, confirmed


def profile(args, memory, smi, scope, threads, layers, cpu_moe, depth):
    command = [
        str(args.bench), "-m", str(args.model), "--offline", "--repack", str(int(args.repack)),
        "-b", str(args.batch), "-ub", str(args.ubatch), "-ngl", str(layers),
        "-ncmoe", str(cpu_moe), "-t", str(threads), "-d", str(depth),
        "-p", str(args.prompt_tokens), "-n", str(args.generation_tokens),
        "-r", str(args.repetitions), "-o", "json", "--verbose",
    ]
    baseline = {gpu["index"]: gpu for gpu in gpu_snapshot(smi)}
    gpu_peak = {index: gpu["used_mib"] for index, gpu in baseline.items()}
    total, available_start = memory.host()
    available_min = available_start
    cgroup_start = cgroup_peak = cgroup_usage(scope)
    rss_peak = None
    samples = 0
    timed_out = False
    started = time.monotonic()
    with tempfile.TemporaryFile() as stdout, tempfile.TemporaryFile() as stderr:
        with subprocess.Popen(command, stdout=stdout, stderr=stderr) as child:
            try:
                while child.poll() is None:
                    if time.monotonic() - started >= args.timeout:
                        timed_out = True
                        break
                    current, peak = memory.process(child.pid)
                    for value in (current, peak):
                        if value is not None:
                            rss_peak = max(rss_peak or 0, value)
                    _, available = memory.host()
                    if available is not None:
                        available_min = min(available, available_min if available_min is not None else available)
                    used_in_scope = cgroup_usage(scope)
                    if used_in_scope is not None:
                        cgroup_peak = max(cgroup_peak or 0, used_in_scope)
                    for gpu in gpu_snapshot(smi):
                        index, used = gpu["index"], gpu["used_mib"]
                        if used is not None:
                            gpu_peak[index] = max(gpu_peak.get(index) or 0, used)
                    samples += 1
                    try:
                        remaining = max(0, args.timeout - (time.monotonic() - started))
                        child.wait(timeout=min(remaining, args.sample_seconds))
                    except subprocess.TimeoutExpired:
                        pass
            finally:
                if child.poll() is None:
                    child.kill()
                child.wait()
        stderr_size = stderr.seek(0, os.SEEK_END)
        stderr.seek(0)
        log = stderr.read(2_000_000).decode("utf-8", errors="replace")
        if stderr_size > 2_000_000:
            stderr.seek(-16_000, os.SEEK_END)
            log += stderr.read().decode("utf-8", errors="replace")
        stdout.seek(0)
        raw_json = stdout.read(8_000_001)
    resident = sorted({tuple(map(int, parts)) for parts in re.findall(
        r"offloaded (\d+)/(\d+) layers to GPU", log)})
    result = {
        "command": command, "requested_gpu_layers": layers, "cpu_moe_layers": cpu_moe,
        "threads": threads, "depth_tokens": depth, "exit_code": child.returncode,
        "elapsed_seconds": round(time.monotonic() - started, 3),
        "memory_samples": samples, "process_peak_resident_kib": rss_peak,
        "host_total_ram_kib": total, "host_available_baseline_kib": available_start,
        "host_available_min_kib": available_min,
        "cgroup_baseline_bytes": cgroup_start, "cgroup_sampled_peak_bytes": cgroup_peak,
        "devices": [
            {"index": index, **baseline.get(index, {}), "peak_used_mib": peak,
             "delta_used_mib": peak - baseline[index]["used_mib"] if peak is not None
             and index in baseline and baseline[index]["used_mib"] is not None else None}
            for index, peak in sorted(gpu_peak.items())
        ],
        "offloaded_and_total_layers": resident,
    }
    try:
        if timed_out or child.returncode:
            raise ValueError("profile timed out" if timed_out else f"llama-bench exited {child.returncode}")
        if len(raw_json) > 8_000_000:
            raise ValueError("llama-bench JSON exceeded 8 MB")
        rows = json.loads(raw_json, parse_constant=invalid_json_number)
        result["raw_llama_bench"] = rows
        result.update(summarize(rows, args.prompt_tokens, args.generation_tokens, depth, args.repetitions))
        assignments, confirmed = gpu_placement(rows, log)
        result.update(assigned_layers_by_device=assignments, gpu_offload_confirmed=confirmed)
        if layers and not confirmed:
            raise ValueError("GPU layer offload was requested but not confirmed by llama-bench")
        result["status"] = "measured"
    except (UnicodeError, ValueError, TypeError, KeyError) as error:
        result.update(status="failed", error=str(error), stderr_tail=log[-12_000:])
    return result


def integers(value):
    return [int(number) for number in value.split(",")]


def layer_list(value):
    return [999 if count == "all" else int(count) for count in value.split(",")]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--bench", type=Path, required=True)
    parser.add_argument("--model", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--environment", choices=("cloud", "target", "other"), required=True)
    parser.add_argument("--threads", type=integers, default=[6], help="comma-separated CPU thread counts")
    parser.add_argument("--gpu-layers", type=layer_list, default=[0],
                        help="comma-separated offload counts; use all to request all layers")
    parser.add_argument("--cpu-moe", type=integers, default=[0],
                        help="comma-separated counts of early MoE layers whose experts stay on CPU")
    parser.add_argument("--depth", type=integers, default=[0], help="comma-separated prefix token counts")
    parser.add_argument("--prompt-tokens", type=int, default=512)
    parser.add_argument("--generation-tokens", type=int, default=64)
    parser.add_argument("--repetitions", type=int, default=3)
    parser.add_argument("--batch", type=int, default=256)
    parser.add_argument("--ubatch", type=int, default=128)
    parser.add_argument("--repack", action="store_true")
    parser.add_argument("--timeout", type=int, default=600, help="seconds per profile")
    parser.add_argument("--sample-seconds", type=float, default=0.25)
    parser.add_argument("--no-gpu-sampling", action="store_true", help="skip the nvidia-smi sidecar")
    args = parser.parse_args()
    if (min(args.threads + [args.prompt_tokens, args.generation_tokens, args.repetitions,
                            args.batch, args.ubatch, args.timeout]) < 1
            or min(args.gpu_layers + args.cpu_moe + args.depth) < 0
            or args.ubatch > args.batch or not 0.05 <= args.sample_seconds <= 10):
        parser.error("invalid token, batch, thread, depth, layer, timeout or sampling settings")
    try:
        args.bench = args.bench.resolve(strict=True)
        args.model = args.model.resolve(strict=True)
        if not args.bench.is_file() or not args.model.is_file():
            raise ValueError("--bench and --model must point to files")
        scope = cgroup_scope()
        smi = None if args.no_gpu_sampling else shutil.which("nvidia-smi")
        report = {
            "schema": 1, "environment_label": args.environment, "system": platform.platform(),
            "started_utc": datetime.now(timezone.utc).isoformat(),
            "architecture": platform.machine(), "logical_cpus": os.cpu_count(),
            "processor": platform.processor() or fields(Path("/proc/cpuinfo")).get("model name"),
            "cgroup_v2": cgroup_limits(scope), "model_files": model_files(args.model),
            "devices": gpu_snapshot(smi),
            "nvidia_smi_sampling": bool(smi),
            "sample_interval_requested_seconds": args.sample_seconds, "profiles": [],
        }
        memory = Memory()
        with args.output.open("x", encoding="utf-8") as output:
            try:
                for settings in product(args.threads, args.gpu_layers, args.cpu_moe, args.depth):
                    row = profile(args, memory, smi, scope, *settings)
                    report["profiles"].append(row)
                    print(f"threads/layers/cpu-moe/depth={settings}: {row['status']}", flush=True)
            finally:
                json.dump(report, output, ensure_ascii=False, indent=2, allow_nan=False)
                output.write("\n")
    except (OSError, ValueError) as error:
        parser.exit(2, f"{error}\n")
    return int(any(row["status"] != "measured" for row in report["profiles"]))


if __name__ == "__main__":
    raise SystemExit(main())
