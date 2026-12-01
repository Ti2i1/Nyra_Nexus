"""Bounded text-only adapters for official HTTPS APIs. Invoked by the hybrid broker."""

import json
import os
import re
import sys
import time
from email.utils import parsedate_to_datetime
from urllib.error import HTTPError, URLError
from urllib.request import ProxyHandler, Request, build_opener

from .provider import NoRedirect


def request(provider, model, key, prompt, output_limit):
    if not re.fullmatch(r"[A-Za-z0-9._-]{1,100}", model):
        raise ValueError("Invalid official model identifier")
    headers = {"Content-Type": "application/json"}
    if provider == "claude":
        endpoint = "https://api.anthropic.com/v1/messages"
        headers.update({"x-api-key": key, "anthropic-version": "2023-06-01"})
        body = {"model": model, "max_tokens": output_limit, "temperature": 0,
                "messages": [{"role": "user", "content": prompt}]}
    elif provider == "gemini":
        endpoint = f"https://generativelanguage.googleapis.com/v1beta/models/{model}:generateContent"
        headers["x-goog-api-key"] = key
        body = {"contents": [{"role": "user", "parts": [{"text": prompt}]}],
                "generationConfig": {"maxOutputTokens": output_limit, "responseMimeType": "application/json"}}
    else:
        raise ValueError("Unknown provider")
    return Request(endpoint, json.dumps(body).encode(), headers, method="POST")


def completion(provider, data):
    if provider == "claude":
        if data.get("stop_reason") not in {"end_turn", "stop_sequence"}:
            raise ValueError("Claude response did not complete as text")
        text = "".join(part["text"] for part in data["content"] if part["type"] == "text")
        usage = data["usage"]
        input_tokens = sum(usage.get(key, 0) for key in
                           ("input_tokens", "cache_read_input_tokens", "cache_creation_input_tokens"))
        output_tokens = usage["output_tokens"]
    else:
        candidate, *_ = data["candidates"]
        if candidate.get("finishReason") != "STOP":
            raise ValueError("Gemini response did not complete as text")
        text = "".join(part["text"] for part in candidate["content"]["parts"]
                       if "text" in part and not part.get("thought"))
        usage = data["usageMetadata"]
        input_tokens = usage["promptTokenCount"]
        output_tokens = usage.get("candidatesTokenCount", 0) + usage.get("thoughtsTokenCount", 0)
    if any(type(n) is not int or n < 0 for n in (input_tokens, output_tokens)):
        raise ValueError("Invalid usage metadata")
    if len(text) > 24_000:
        raise ValueError("Frontier answer exceeds the project limit")
    if text.strip().startswith("```"):
        text = text.strip().removeprefix("```json").removesuffix("```").strip()
    return {"answer": json.loads(text), "input_tokens": input_tokens, "output_tokens": output_tokens}


def retry_seconds(value):
    if value.isdecimal() and len(value) <= 6:
        return int(value)
    try:
        return max(0, int(parsedate_to_datetime(value).timestamp() - time.time() + 1))
    except (ValueError, TypeError, OverflowError, OSError):
        return None


def exchange(provider, model, key_env, prompt, output_limit, timeout):
    key = os.environ.get(key_env, "")
    if not key or len(key) > 1024 or any(not 33 <= ord(char) <= 126 for char in key):
        raise ValueError("Set the operator's provider credential")
    opener = build_opener(ProxyHandler({}), NoRedirect())
    try:
        with opener.open(request(provider, model, key, prompt, output_limit), timeout=timeout) as response:
            raw = response.read(256_001)
    except HTTPError as error:
        # Keep only status and a bounded numeric retry hint. Error bodies may contain project data.
        return {"error": f"HTTP {error.code}", "status": error.code,
                "retry_seconds": retry_seconds(error.headers.get("Retry-After", ""))}
    if len(raw) > 256_000:
        raise ValueError("Frontier response exceeds transport limit")
    return completion(provider, json.loads(raw))


if __name__ == "__main__":
    try:
        print(json.dumps(exchange(*json.load(sys.stdin))))
    except (OSError, URLError, ValueError, KeyError, TypeError, IndexError, AttributeError) as error:
        # The parent records failed calls against the reservation. Never print keys or upstream bodies.
        print(json.dumps({"error": type(error).__name__}))
