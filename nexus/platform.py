"""Linux host checks and opt-in access to the Windows host from WSL2 NAT."""

import ipaddress
from pathlib import Path
import re
import sys
from urllib.parse import urlsplit, urlunsplit

from .process import run


PRIVATE_NETWORKS = tuple(ipaddress.IPv4Network(cidr)
                         for cidr in ("10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"))


def platform_name(release=None):
    if release is None:
        release = Path("/proc/sys/kernel/osrelease").read_text()
    release = release.lower()
    if "wsl2" in release or "microsoft-standard" in release:
        return "wsl2"
    return "wsl1" if "microsoft" in release else "linux"


def nat_gateway(routes):
    gateways = set()
    for line in routes.splitlines():
        fields = line.split()
        if len(fields) < 8 or fields[0:2] != ["eth0", "00000000"] or fields[7] != "00000000":
            continue
        if not re.fullmatch(r"[0-9A-Fa-f]{8}", fields[2]) or not re.fullmatch(r"[0-9A-Fa-f]+", fields[3]):
            continue
        if int(fields[3], 16) & 3 == 3:  # RTF_UP and RTF_GATEWAY
            gateways.add(ipaddress.IPv4Address(int(fields[2], 16).to_bytes(4, "little")))
    if len(gateways) != 1:
        raise ValueError("WSL2 NAT needs exactly one IPv4 default gateway on eth0")
    gateway = gateways.pop()
    if not any(gateway in network for network in PRIVATE_NETWORKS):
        raise ValueError("WSL2 NAT gateway is outside RFC 1918 private IPv4 space")
    return str(gateway)


def require_nat_mode():
    try:
        result = run(["/usr/bin/wslinfo", "--networking-mode"], env={}, timeout=2, limit=1_000)
    except OSError as error:
        raise ValueError("Could not run wslinfo; update WSL from Windows with wsl.exe --update") from error
    if result.code or result.reason or result.output.strip().lower() != "nat":
        raise ValueError("wsl2-nat requires active NAT mode as reported by wslinfo; use loopback in mirrored mode")


def endpoint(base_url, connection):
    # Revalidate in the transport subprocess before any request.
    from .config import local_url

    base_url = local_url(base_url)
    if connection == "loopback":
        return base_url
    if connection != "wsl2-nat" or platform_name() != "wsl2":
        raise ValueError("wsl2-nat requires a WSL2 kernel and standard NAT networking")
    url = urlsplit(base_url)
    if url.hostname != "127.0.0.1" or url.scheme != "http":
        raise ValueError("wsl2-nat needs an http://127.0.0.1 base URL as a port/path template")
    require_nat_mode()
    host = nat_gateway(Path("/proc/net/route").read_text())
    authority = f"{host}:{url.port}" if url.port is not None else host
    return urlunsplit(url._replace(netloc=authority))


def filesystem_type(path, mountinfo):
    def unescape(value):
        return re.sub(r"\\([0-7]{3})", lambda match: chr(int(match[1], 8)), value)

    mounts = []
    for line in mountinfo.splitlines():
        before, _, after = line.partition(" - ")
        fields, filesystem = before.split(), after.split()
        if len(fields) >= 5 and filesystem:
            mount = Path(unescape(fields[4]))
            if path.is_relative_to(mount):
                mounts.append((len(mount.parts), filesystem[0]))
    return max(mounts, key=lambda match: match[0])[1] if mounts else None


def require_linux_paths(paths):
    if sys.platform != "linux":
        raise ValueError("Nexus requires Linux or WSL2")
    platform = platform_name()
    if platform == "wsl1":
        raise ValueError("Nexus requires WSL2. Check the distro version with wsl.exe --list --verbose.")
    if platform == "wsl2":
        mounts = Path("/proc/self/mountinfo").read_text()
        for path in paths:
            if filesystem_type(path, mounts) in {"9p", "drvfs"}:
                raise ValueError(f"Store Nexus and project files on the WSL Linux filesystem: {path}")


def require_no_windows_interop():
    if platform_name() != "wsl2":
        return
    binfmt = Path("/proc/sys/fs/binfmt_misc")
    for item in binfmt.glob("WSLInterop*"):
        if item.read_text().startswith("enabled"):
            raise RuntimeError(
                "WSL Windows executable interop is enabled. Set [interop] enabled=false in "
                "/etc/wsl.conf and restart the distro from Windows before running sandbox tests."
            )
