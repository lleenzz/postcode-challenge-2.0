#!/usr/bin/env python3
"""Grade the local consultation API and account for each real provider response."""

import argparse
from collections import Counter, defaultdict
from datetime import datetime, timezone
from http.cookiejar import CookieJar
import json
import math
from pathlib import Path
import re
import secrets
import ssl
import subprocess
import time
from urllib.error import HTTPError, URLError
from urllib.parse import urlsplit
from urllib.request import HTTPSHandler, HTTPCookieProcessor, ProxyHandler, Request, build_opener
from uuid import uuid4

from consultation_evaluation_cases import CASES, HOLDOUT

CLASSIFY_LOG = re.compile(r'POST /(classify(?:-basket)?) HTTP/1\.1" (\d{3})')
INTENT_ROUTE = "/api/consultation"
CALC_ROUTE = "/api/demand/calc/subscription"
MODES = ("live", "fallback")
INTERVAL = 2.15  # Public consultation allows 30 requests per minute.
CONTINUABLE_TOPICS = {"price", "report", "operations", "invoices", "points", "benefits", "calculator"}


class Session:
    def __init__(self, base, tls):
        self.base = base
        self.token = ""
        self.client = build_opener(ProxyHandler({}), HTTPSHandler(context=tls),
                                   HTTPCookieProcessor(CookieJar()))

    def send(self, path, body=None):
        headers = {"Accept": "application/json"}
        data = None
        if body is not None:
            data = json.dumps(body, ensure_ascii=False).encode()
            headers.update({"Content-Type": "application/json", "X-CSRF-Token": self.token})
        try:
            with self.client.open(Request(self.base + path, data=data, headers=headers), timeout=20) as response:
                return response.status, {} if response.status == 204 else json.load(response)
        except HTTPError as error:
            with error:
                return error.code, json.load(error)

    def require(self, path, body=None, status=200):
        actual, value = self.send(path, body)
        if actual != status:
            raise RuntimeError(f"Fixture {path}: HTTP {actual}, expected {status}")
        return value

    def csrf(self):
        data = self.require("/api/auth/csrf")
        self.token = data["token"]
        return data

    def register(self):
        csrf = self.csrf()
        credentials = {"email": f"audit-{uuid4().hex}@example.com", "password": secrets.token_urlsafe(24)}
        self.require("/api/auth/register", {
            **credentials,
            "personalDataConsent": True, "consentVersion": csrf["consentVersion"],
        }, status=201)
        self.require("/api/auth/login", credentials, status=204)
        self.csrf()


def fixture(base, tls):
    sessions = {role: Session(base, tls) for role in ("guest", "customer", "owner")}
    sessions["guest"].csrf()
    for role in ("customer", "owner"):
        sessions[role].register()
    # Generate a disposable INN-shaped value with the required checksum.
    digits = [9, 9] + [secrets.randbelow(10) for _ in range(7)]
    checksum = sum(a * b for a, b in zip(digits, [2, 4, 10, 3, 5, 9, 4, 6, 8])) % 11 % 10
    company = sessions["owner"].require("/api/business/companies", {
        "name": "Синтетическая компания для оценки", "inn": "".join(map(str, [*digits, checksum])),
        "kpp": "990101001",
    }, status=201)
    return sessions, company["id"]


def rub(value):
    return f"{'−' if value < 0 else ''}{abs(value) // 100},{abs(value) % 100:02d} ₽"


def expected_facts(case, tariffs, categories, services, quotes):
    facts = list(case["facts"])
    prices = [case["price"]] if "price" in case else case.get("prices", [])
    for code, months in prices:
        plan = tariffs[code]
        amount = rub(months * plan["price_kopecks"])
        duration = " за 12 месяцев" if months == 12 else ""
        facts.append(rf'«?{re.escape(plan["name"])}»? — {re.escape(amount + duration)}')
    if "category" in case:
        plan = tariffs[case["category"]]
        facts.extend([rf'{plan["category_limit"]} из {len(categories)}',
                      *map(re.escape, categories), r"демонстрацион"])
    if "basket" not in case:
        return facts
    quantities = case["basket"]
    for service, name in services.items():
        if service in quantities:
            facts.append(re.escape(f"{name} — {quantities[service]}") + r"\b")
        else:
            facts.append(rf"В расчёте за месяц:(?![^\n]*{re.escape(name)} — \d+)")
    if not quantities:
        facts.append(r"платных услуг для расчёта не указано")
    quote = quotes[tuple(sorted(quantities.items()))]
    annual = case.get("annual", False)
    for item in quote["items"]:
        code, name, net = item["code"], item["name"], item["net_savings_kopecks"]
        price = tariffs[code]["price_kopecks"] + item["seat_cost_kopecks"]
        if annual:
            saving = (f"экономия после оплаты {rub(net * 12)}" if net > 0 else
                      f"подписка дороже полученных льгот на {rub(-net * 12)}" if net < 0 else
                      "подписка окупается без дополнительной экономии")
            facts.append(re.escape(f"{name} — подписка {rub(price * 12)} за год") +
                         r"[^\n]*" + re.escape(saving))
        else:
            facts.append(re.escape(f"{name} — подписка {rub(price)}, итог после оплаты {rub(net)}."))
    recommended = quote.get("recommended_tariff")
    if annual:
        facts.append(r"одинаковом объёме услуг каждый месяц")
    elif recommended:
        facts.append(re.escape(f'Наибольшая чистая выгода у тарифа «{tariffs[recommended]["name"]}»'))
    else:
        facts.append(r"ни один тариф не даёт положительной экономии")
    facts.append(r"демо")
    return facts


def chat_payload(case, company, previous):
    body = {"context": case.get("context", "public"), "question": case["question"]}
    if case.get("company"):
        body["company_id"] = company
    topic = previous.get("topic")
    if topic in CONTINUABLE_TOPICS:
        body["previous_topic"] = topic
        if topic in {"price", "calculator"}:
            if previous.get("annual"):
                body["previous_annual"] = True
            if previous.get("plan") and (topic == "price" or previous.get("annual")):
                body["previous_plan"] = previous["plan"]
        if topic == "calculator" and previous.get("service"):
            body["previous_service"] = previous["service"]
        if topic == "price" and previous.get("plans"):
            body["previous_plans"] = previous["plans"]
    return body


def grade(case, status, answer, facts):
    expected_status = case.get("status", 200)
    if status != expected_status:
        return {"http": False}
    if status != 200:
        return {"http": True, "access_error": "error" in answer and "text" not in answer}
    text = answer.get("text", "")
    return {
        "http": True,
        "kind": answer.get("kind") == case.get("kind", "answer"),
        "facts": {regex: bool(re.search(regex, text, re.I)) for regex in facts},
        "forbidden": {regex: bool(re.search(regex, text, re.I)) for regex in case.get("forbid", [])},
        "sources": [source["url"] for source in answer.get("sources", [])] == case["sources"],
        "source_metadata": all(source.get("title") for source in answer.get("sources", [])),
    }


def passed(checks):
    return all(value for key, value in checks.items() if key not in {"facts", "forbidden"}) and \
        all(checks.get("facts", {}).values()) and not any(checks.get("forbidden", {}).values())


def utc_time(seconds):
    return datetime.fromtimestamp(seconds, timezone.utc).isoformat()


def docker_time(timestamp):
    # Docker produces nanoseconds, while Python 3.10 only accepts microseconds.
    timestamp = re.sub(r"(\.\d{6})\d+(?=Z$|[+-]\d{2}:\d{2}$)", r"\1", timestamp)
    return datetime.fromisoformat(timestamp.replace("Z", "+00:00")).timestamp()


def attach_provider_events(rows, container):
    if not container:
        return
    logs = subprocess.run(["docker", "logs", "--timestamps", "--since", utc_time(rows[0]["start"] - 1),
                           container], capture_output=True, text=True, check=True)
    events = []
    for line in (logs.stdout + "\n" + logs.stderr).splitlines():
        timestamp, _, event = line.partition(" ")
        match = CLASSIFY_LOG.search(event)
        if match or "gigachat " in event:
            events.append((docker_time(timestamp),
                           dict(route=match[1], status=int(match[2])) if match else {"error": event.strip()}))
    for row in rows:
        row["provider_events"] = [event for stamp, event in events if row["start"] <= stamp <= row["end"] + 0.2]
        statuses = [event["status"] for event in row["provider_events"] if "status" in event]
        row["model"] = "responded" if 200 in statuses else "failed" if statuses or row["provider_events"] else "no_call"


def percentile(values, fraction):
    if not values:
        return None
    return sorted(values)[math.ceil(len(values) * fraction) - 1]


def summary(rows):
    groups = defaultdict(Counter)
    stats = Counter()
    latencies = defaultdict(list)
    for row in rows:
        model = row.get("model", "unobserved")
        latencies[model].append(row["latency_ms"])
        groups[row["group"]]["total"] += 1
        groups[row["group"]]["passed"] += row["passed"]
        stats[model] += 1
        stats[model + "_passed"] += row["passed"]
        stats["passed"] += row["passed"]
        checks = row["checks"]
        for criterion in ("kind", "sources", "source_metadata", "http"):
            if criterion in checks:
                stats[criterion + "_checked"] += 1
                stats[criterion + "_passed"] += checks[criterion]
        stats["facts_checked"] += len(checks.get("facts", {}))
        stats["facts_passed"] += sum(checks.get("facts", {}).values())
        stats["forbidden_hit"] += any(checks.get("forbidden", {}).values())
        stats["false_refusal"] += row["expected"]["kind"] == "answer" and \
            row["response"].get("kind") in {"out_of_scope", "insufficient_data", "clarification"}
    latencies["all"] = [row["latency_ms"] for row in rows]
    return {"total": len(rows), "counts": dict(stats), "groups": groups,
            "latency_ms": {key: {"p50": percentile(values, 0.50), "p95": percentile(values, 0.95),
                                 "max": max(values)} for key, values in latencies.items()}}


def run(args):
    tls = ssl.create_default_context(cafile=args.ca)
    sessions, company = fixture(args.url, tls)
    guest = sessions["guest"]
    tariffs = {item["code"]: item for item in guest.require("/api/tariffs")["items"]}
    categories = [item["name"] for item in guest.require("/api/categories")["items"]]
    services = {item["code"]: item["name"] for item in guest.require(CALC_ROUTE)["b2c"]}
    suite = HOLDOUT if args.suite == "holdout" else CASES
    cases = [case for case in suite if not args.group or case["group"] in args.group]
    if not cases:
        raise ValueError("No scenarios selected")
    constants = {tuple(sorted(case["basket"].items())) for case in cases if "basket" in case}
    quotes = {key: guest.require(CALC_ROUTE, {"audience": "b2c", "seats": 1, "quantities": dict(key)})
              for key in sorted(constants)}
    rows = []
    for repeat in range(args.repeat):
        dialogue = {}
        next_at = time.monotonic()
        for case in cases:
            role = case.get("role", "guest")
            dialog = case.get("dialog")
            payload = chat_payload(case, company, dialogue.get(dialog, {}))
            facts = expected_facts(case, tariffs, categories, services, quotes)
            time.sleep(max(0, next_at - time.monotonic()))
            next_at = time.monotonic() + INTERVAL
            start = time.time()
            duration = time.monotonic()
            try:
                status, response = sessions[role].send(INTENT_ROUTE, payload)
            except (TimeoutError, URLError, json.JSONDecodeError) as error:
                status, response = 0, {"transport_error": type(error).__name__}
            end = time.time()
            latency = round((time.monotonic() - duration) * 1000)
            if dialog and status == 200:
                dialogue[dialog] = response
            checks = grade(case, status, response, facts)
            rows.append(dict(id=case["id"], group=case["group"], repeat=repeat + 1, request=payload,
                             expected={"kind": case.get("kind", "answer"), "sources": case["sources"], "facts": facts,
                                       "status": case.get("status", 200), "forbid": case.get("forbid", [])},
                             critical=case.get("critical", False), status=status, response=response, checks=checks,
                             passed=passed(checks), start=start, end=end, latency_ms=latency))
            print(f"{repeat + 1} {case['id']}: HTTP {status} {latency} ms {'PASS' if passed(checks) else 'FAIL'}",
                  flush=True)
        # The next repeat shares the same public rate limiter.
        if repeat + 1 < args.repeat:
            time.sleep(INTERVAL)
    # Keep the API results recoverable if collection of Docker logs fails.
    checkpoint = args.output.with_suffix(".partial.json")
    checkpoint.write_text(json.dumps({"mode": args.mode, "rows": rows}, ensure_ascii=False, indent=2) + "\n",
                          encoding="utf-8")
    try:
        attach_provider_events(rows, args.container)
        log_error = False
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        print(f"Provider log could not be verified ({type(error).__name__}).", flush=True)
        log_error = True
    result = {"mode": args.mode, "provider_log_error": log_error,
              "summary": summary(rows), "rows": rows}
    args.output.write_text(json.dumps(result, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    if not log_error:
        checkpoint.unlink()
    print(json.dumps(result["summary"], ensure_ascii=False, indent=2))
    if log_error or (args.mode == "live" and not any(row.get("model") == "responded" for row in rows)) or (
        args.mode == "fallback" and any(row.get("model") not in {None, "no_call"} for row in rows)
    ):
        return 2
    return int(not all(row["passed"] for row in rows))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--url", default="https://localhost:18443")
    parser.add_argument("--ca", type=Path, required=True, help="Local Caddy CA certificate")
    parser.add_argument("--mode", choices=MODES, required=True)
    parser.add_argument("--container", help="Isolated AI container name for time-correlated access logs")
    parser.add_argument("--repeat", type=int, default=1)
    parser.add_argument("--suite", choices=("benchmark", "holdout"), default="benchmark")
    parser.add_argument("--group", action="append", choices=sorted({case["group"] for case in CASES + HOLDOUT}))
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if urlsplit(args.url).hostname not in {"localhost", "127.0.0.1", "::1"}:
        parser.error("Use an isolated local stand with a disposable database.")
    if not 1 <= args.repeat <= 5:
        parser.error("--repeat must be between 1 and 5")
    if args.mode == "live" and not args.container:
        parser.error("--container is required in live mode to verify provider participation")
    raise SystemExit(run(args))
