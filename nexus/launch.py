"""Re-enter trusted Nyra_Nexus commands from source or from a frozen launcher."""

import sys


def module_command(module, *args):
    if getattr(sys, "frozen", False):
        return [sys.executable, "--internal-module", module, *args]
    return [sys.executable, "-m", module, *args]
