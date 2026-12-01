"""Start the packaged console from an empty workspace and query its real dashboard."""

import argparse
import json
from pathlib import Path
from queue import Queue
import subprocess
import sys
import tempfile
from threading import Thread
from urllib.request import Request, urlopen


def smoke(executable):
    with tempfile.TemporaryDirectory(prefix="nyra-smoke-") as name:
        command = [str(executable), "--no-browser", "--data-dir", str(Path(name) / "data")]
        with subprocess.Popen(command, cwd=name, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                              text=True, encoding="utf-8") as child:
            try:
                output = Queue()
                reader = Thread(target=lambda: output.put(child.stdout.readline()), daemon=True)
                reader.start()
                line = output.get(timeout=20)
                prefix = "Nyra_Nexus is available at "
                if not line.startswith(prefix):
                    raise RuntimeError(line.strip())
                base, token = line.strip()[len(prefix):].split("/#")
                with urlopen(Request(base + "/api/overview",
                                     headers={"Authorization": "Bearer " + token}), timeout=10) as response:
                    overview = json.load(response)
                assert not overview["projects"]
                assert overview["worker_supported"] == (sys.platform == "linux")
                assert overview["hardware"]["cpu_name"]
                with urlopen(Request(base + "/api/shutdown", data=b"{}", headers={
                    "Origin": base, "Authorization": "Bearer " + token, "Content-Type": "application/json",
                }), timeout=5) as response:
                    assert response.status == 200
                assert child.wait(timeout=10) == 0
            finally:
                if child.poll() is None:
                    child.terminate()
                    child.wait(timeout=8)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("executable", type=Path)
    smoke(parser.parse_args().executable.resolve(strict=True))
    print("Portable console starts and shuts down.")
