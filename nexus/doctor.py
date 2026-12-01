"""End-to-end preflight for the sandbox and the configured local model."""

from .platform import endpoint, platform_name
from .provider import LocalProvider
from .sandbox import Sandbox


def diagnose(settings, sandbox_only=False):
    results = {"platform": platform_name()}
    try:
        seconds = Sandbox(settings).preflight()
        results["sandbox"] = {"ok": True, "seconds": seconds}
    except (OSError, RuntimeError) as error:
        results["sandbox"] = {"ok": False, "error": str(error)}
    if sandbox_only or settings.provider == "simulated":
        return results

    provider = LocalProvider(settings)
    by_model = {}
    results["provider"] = {"connection": settings.connection, "models": by_model}
    try:
        address = endpoint(settings.base_url, settings.connection)
        results["provider"]["endpoint"] = address + "/chat/completions"
        for model in dict.fromkeys(dict(settings.models).values()):
            try:
                reply = provider.probe(model)
                by_model[model] = {"ok": True, "seconds": reply.seconds, "tokens": reply.tokens}
            except (OSError, RuntimeError, ValueError) as error:
                by_model[model] = {"ok": False, "error": str(error)}
        results["provider"]["ok"] = all(result["ok"] for result in by_model.values())
    except (OSError, RuntimeError, ValueError) as error:
        results["provider"].update(ok=False, error=str(error))
    return results
