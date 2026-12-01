"""Build a native onedir launcher, with assembly and verification kept separate."""

import argparse
import hashlib
from importlib.metadata import distribution
from pathlib import Path
import platform
import shutil
import subprocess
import sys
import sysconfig
import tempfile


ROOT = Path(__file__).resolve().parents[1]
APP = "Nyra_Nexus"


def notices(app):
    folder = app / "licenses"
    folder.mkdir()
    python = next((path for path in (
        Path(sysconfig.get_path("stdlib")) / "LICENSE.txt",
        Path(sys.base_prefix) / "LICENSE.txt",
    ) if path.is_file()), None)
    if python is None:
        raise RuntimeError("The CPython distribution must include its license text.")
    shutil.copyfile(python, folder / "CPython.txt")
    pyinstaller = distribution("pyinstaller")
    copying = next(file for file in pyinstaller.files if file.name == "COPYING.txt")
    shutil.copyfile(pyinstaller.locate_file(copying), folder / "PyInstaller.txt")
    for filename in ("LICENSE", "THIRD_PARTY_NOTICES.md"):
        shutil.copyfile(ROOT / filename, app / filename)


def system_libraries(app):
    internal = app / "_internal"
    # The test runner intentionally uses the independently installed libseccomp.
    for path in internal.glob("libseccomp.so*"):
        path.unlink()
    if sys.platform != "linux" or not shutil.which("dpkg-query"):
        return
    notices_dir = app / "licenses"
    libraries = sorted(path.name for path in internal.iterdir() if ".so" in path.name)
    copied = set()
    for name in libraries:
        query = subprocess.run(["dpkg-query", "-S", "*/" + name], capture_output=True, text=True)
        for line in query.stdout.splitlines():
            package, marker, _ = line.partition(": ")
            if not marker:
                continue
            package = package.partition(":")[0]
            filename = Path("/usr/share/doc") / package / "copyright"
            if package not in copied and filename.is_file():
                shutil.copyfile(filename, notices_dir / (package + ".txt"))
                copied.add(package)


def build(destination):
    with tempfile.TemporaryDirectory(prefix="nyra-assembly-") as directory:
        stage = Path(directory)
        subprocess.run(
            [sys.executable, "-m", "PyInstaller", "--noconfirm", "--clean", "--onedir", "--name", APP,
             "--distpath", str(stage / "dist"), "--workpath", str(stage / "work"),
             "--specpath", str(stage), "--hidden-import", "nexus.__main__",
             "--hidden-import", "nexus.provider", "--hidden-import", "nexus.frontier", "--exclude-module", "readline",
             *(value for tree in ("web", "reference", "benchmarks")
               for value in ("--add-data", f"{ROOT / 'nexus' / tree}:nexus/{tree}")),
             str(ROOT / "nexus/entry.py")],
            cwd=ROOT, check=True,
        )
        app = stage / "dist" / APP
        notices(app)
        system_libraries(app)
        shutil.copyfile(ROOT / "docs/console.md", app / "START.md")
        destination.mkdir(parents=True, exist_ok=True)
        platform_name = "windows" if sys.platform == "win32" else "linux"
        name = f"{APP}-{platform_name}-{platform.machine().lower()}"
        extension = "zip" if sys.platform == "win32" else "gztar"
        file = Path(shutil.make_archive(str(destination / name), extension, root_dir=app.parent, base_dir=APP))
    with file.open("rb") as stream:
        checksum = hashlib.file_digest(stream, "sha256").hexdigest()
    Path(str(file) + ".sha256").write_text(f"{checksum}  {file.name}\n", encoding="utf-8")
    print(file)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--out", type=Path, default=Path("dist"))
    args = parser.parse_args()
    build(args.out.resolve())


if __name__ == "__main__":
    main()
