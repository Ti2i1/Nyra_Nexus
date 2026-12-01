"""Shared, provider-independent retrieval of lessons with verification evidence."""

import re


def terms(text):
    return set(re.findall(r"\b\w{3,48}\b", text.casefold()))


def lessons(store, query="", limit=3):
    key = terms(query)
    matches = []
    for event in store.history(kinds=("hybrid_lesson",), limit=200):
        note = event["data"]
        score = len(key & terms(note["scope"]))
        if score or not key:
            matches.append((score, event["id"], {
                "lesson": event["detail"], "scope": note["scope"], "commit": note["commit"],
                "source": note["source"], "independent_checks_sha256": note["checks_sha256"],
            }))
    matches.sort(key=lambda result: result[:2], reverse=True)
    return [result[2] for result in matches[:limit]]


def for_task(store, task):
    guidance = [{"advice": event["detail"], "source": event["data"]["provider"]}
                for event in store.history(task=task["id"], kinds=("hybrid_handoff",), limit=2)]
    verified = lessons(store, task["title"] + " " + task["description"])
    context = {}
    if guidance:
        context["unverified_external_advice"] = guidance
    if verified:
        context["verified_lessons"] = verified
    return context
