"""Entry point for the portable desktop console."""

import runpy
import sys


def main():
    if len(sys.argv) >= 3 and sys.argv[1] == "--internal-module":
        module = sys.argv[2]
        if module not in {"nexus.console", "nexus.__main__", "nexus.provider", "nexus.frontier"}:
            sys.exit("Unknown internal command")
        sys.argv = [module, *sys.argv[3:]]
        runpy.run_module(module, run_name="__main__", alter_sys=True)
        return 0
    from nexus.console import main as console_main
    return console_main()


if __name__ == "__main__":
    sys.exit(main())
