"""Shared role routing for llama.cpp and local Chat Completions servers."""

from dataclasses import dataclass
import json
import os
import sys
import time
from urllib.error import HTTPError, URLError
from urllib.request import HTTPRedirectHandler, ProxyHandler, Request, build_opener

from .platform import endpoint
from .launch import module_command
from .process import run


@dataclass(frozen=True)
class Completion:
    data: dict
    model: str
    seconds: float
    tokens: int | None
    prompt_tokens: int | None = None
    completion_tokens: int | None = None


class ProviderError(RuntimeError):
    pass


RESPONSE_SCHEMAS = {
    "decompose": {
        "type": "object",
        "properties": {"steps": {
            "type": "array", "minItems": 1, "maxItems": 8,
            "items": {
                "type": "object",
                "properties": {"target": {"type": "string"}, "goal": {"type": "string"},
                               "after": {"type": "array", "items": {"type": "string"}, "maxItems": 7}},
                "required": ["target", "goal", "after"], "additionalProperties": False,
            },
        }},
        "required": ["steps"], "additionalProperties": False,
    },
    "work": {
        "type": "object",
        "properties": {
            "summary": {"type": "string"},
            "changes": {
                "type": "array", "minItems": 1, "maxItems": 8,
                "items": {
                    "type": "object",
                    "properties": {"target": {"type": "string"}, "body": {"type": "string"}},
                    "required": ["target", "body"], "additionalProperties": False,
                },
            },
        },
        "required": ["summary", "changes"], "additionalProperties": False,
    },
    "developer": {
        "type": "object",
        "properties": {
            "summary": {"type": "string"},
            "edits": {
                "type": "array", "minItems": 1, "maxItems": 8,
                "items": {
                    "type": "object",
                    "properties": {key: {"type": "string"} for key in ("path", "old", "new")},
                    "required": ["path", "old", "new"],
                    "additionalProperties": False,
                },
            },
        },
        "required": ["summary", "edits"],
        "additionalProperties": False,
    },
    "reviewer": {
        "type": "object",
        "properties": {"decision": {"enum": ["approve", "changes"]}, "summary": {"type": "string"}},
        "required": ["decision", "summary"],
        "additionalProperties": False,
    },
    "doctor": {
        "type": "object",
        "properties": {"ok": {"type": "boolean"}},
        "required": ["ok"],
        "additionalProperties": False,
    },
}


class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


def exchange(base_url, connection, key_env, body, timeout):
    headers = {"Content-Type": "application/json"}
    if key_env:
        key = os.environ.get(key_env, "")
        if not key or len(key) > 1024 or any(not 33 <= ord(char) <= 126 for char in key):
            raise ProviderError(f"Set a valid bearer token in {key_env}")
        headers["Authorization"] = f"Bearer {key}"
    request = Request(
        endpoint(base_url, connection) + "/chat/completions",
        json.dumps(body).encode(), headers,
    )
    opener = build_opener(ProxyHandler({}), NoRedirect())
    with opener.open(request, timeout=timeout) as response:
        raw = response.read(512_001)
    if len(raw) > 512_000:
        raise ProviderError("Model response exceeded the transport limit")
    payload = json.loads(raw)
    choice = payload["choices"][0]
    if choice.get("finish_reason") == "length":
        raise ProviderError("Completion exceeded the configured generation limit")
    content = choice["message"]["content"]
    if not isinstance(content, str) or len(content) > 65_536:
        raise ProviderError("Invalid completion text")
    usage = payload.get("usage") or {}
    metrics = {}
    for field in ("total_tokens", "prompt_tokens", "completion_tokens"):
        count = usage.get(field)
        metrics[field] = count if type(count) is int and count >= 0 else None
    return {"text": content, **metrics}


class LocalProvider:
    def __init__(self, settings):
        self.settings = settings

    def complete(self, model, role, instruction, context, *, token_limit=None, response_schema=None):
        timeout = self.settings.model_seconds
        body = {
            "model": model,
            "temperature": 0,
            "max_tokens": token_limit or self.settings.max_tokens,
            "messages": [
                {"role": "system", "content": instruction},
                {"role": "user", "content": json.dumps(context, ensure_ascii=False)},
            ],
        }
        if self.settings.json_mode:
            body["response_format"] = {"type": "json_object"}
        if self.settings.schema_mode and role in RESPONSE_SCHEMAS and (
            role != "developer" or self.settings.workflow == "repair"
        ):
            body["response_format"] = {
                "type": "json_schema",
                "json_schema": {"name": f"nexus_{role}", "strict": True,
                                "schema": response_schema or RESPONSE_SCHEMAS[role]},
            }
        try:
            result = run(
                module_command("nexus.provider"), timeout=timeout, limit=400_000,
                data=json.dumps([
                    self.settings.base_url, self.settings.connection, self.settings.api_key_env,
                    body, timeout,
                ]).encode(),
            )
            if result.code or result.reason:
                raise ProviderError(f"Local model request failed: {result.reason or result.output.strip()}")
            response = json.loads(result.output)
            content = response["text"].strip()
            if content.startswith("```"):
                first, _, tail = content.partition("\n")
                if first in ("```", "```json") and tail.endswith("```"):
                    content = tail[:-3].strip()
            value = json.loads(content)
            if not isinstance(value, dict):
                raise ValueError("Completion must be an object")
            return Completion(value, model, result.seconds, response["total_tokens"],
                              response["prompt_tokens"], response["completion_tokens"])
        except (ValueError, KeyError, OSError) as exc:
            raise ProviderError(f"Invalid local completion: {exc}") from exc

    def probe(self, model):
        # Structured reasoning responses can spend part of the limit before emitting JSON.
        token_limit = min(self.settings.max_tokens, 512 if self.settings.schema_mode else 128)
        result = self.complete(
            model, "doctor", 'Return exactly the JSON object {"ok":true}.', {"probe": True},
            token_limit=token_limit,
        )
        if result.data != {"ok": True} or result.data["ok"] is not True:
            raise ProviderError("Model did not return the expected JSON object")
        return result


class SimulatedProvider:
    """Deterministic responses for the duration-parser reference task."""

    def complete(self, model, role, instruction, context):
        start = time.monotonic()
        if role == "planner":
            value = {"plan": "Parse one to nine ASCII digits with s, m or h and reject other input."}
        elif role == "developer":
            seen_failure = any("FAIL:" in item["detail"] for item in context["task_history"])
            multiplier = 3600 if seen_failure else 60
            content = (
                '"""Parse a duration in seconds."""\n\n'
                "import re\n\n\n"
                "def parse_duration(value):\n"
                '    match = re.fullmatch(r"([1-9][0-9]{0,8})([smh])", value)\n'
                '    if not match:\n        raise ValueError("invalid duration")\n'
                f'    return int(match[1]) * {{"s": 1, "m": 60, "h": {multiplier}}}[match[2]]\n'
            )
            value = {"summary": "Implement strict duration parsing.", "files": [
                {"path": "src/duration.py", "content": content},
            ]}
        elif role == "reviewer":
            value = {"decision": "approve", "summary": "The diff implements the documented units."}
        else:
            value = {"title": "Dokumentiere Fehlermeldungen für ungültige Dauern",
                     "description": "Ergänze Beispiele für abgelehnte Eingaben und das ValueError-Verhalten."}
        return Completion(value, model, round(time.monotonic() - start, 3), None)


if __name__ == "__main__":
    try:
        result = exchange(*json.load(sys.stdin))
        print(json.dumps(result))
    except HTTPError as error:
        print(f"HTTP {error.code} from local model server", file=sys.stderr)
        sys.exit(1)
    except (URLError, ValueError, KeyError, TypeError, IndexError, AttributeError, OSError, ProviderError) as error:
        print(f"{type(error).__name__}: {error}"[:350], file=sys.stderr)
        sys.exit(1)
