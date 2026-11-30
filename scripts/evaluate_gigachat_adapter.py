#!/usr/bin/env python3
"""Measure actual model selections through the isolated FastAPI adapter."""

from collections import Counter
from concurrent.futures import ThreadPoolExecutor
import json
import time
from urllib.error import HTTPError, URLError
from urllib.request import Request, urlopen

PASSAGES = {
    "earn": "Баллы начисляются на сумму, оплаченную деньгами, в пределах доступного лимита.",
    "expiry": "Новые баллы действуют шесть календарных месяцев с даты начисления.",
    "spend": "При демооплате баллами можно покрыть до 30% стоимости.",
    "cancel": "В личном кабинете откройте «Подписка», нажмите «Отменить» и подтвердите действие.",
    "renewal": "Продление отключится, а доступ сохранится до конца текущего периода.",
    "duration": "Подписка оформляется на 30 дней.",
    "help": "На странице восстановления пароля укажите почту аккаунта и следуйте подсказкам формы.",
    "family": "Владелец создаёт приглашение, а участник вводит полученный код в блоке семейного доступа.",
    "simulation": "Списания в приложении имитируются.",
}


def intent(name, text, order, expected, evidence=(), **fields):
    indexes = sorted(order.index(key) + 1 for key in evidence)
    return (name, "/classify", {"text": text, "passages": [{"text": PASSAGES[key]} for key in order]},
            {"intent": expected, "passages": indexes, **fields})


SERVICES = {
    "shipping": "Отправление посылки",
    "storage_extension": "Продление хранения (дни)",
    "courier": "Курьерский забор",
    "packaging": "Упаковка посылки",
}


def basket(name, text, services, count, expected, monthly=True):
    return (name, "/classify-basket",
            {"text": text, "quantity_count": count,
             "services": [{"code": key, "name": SERVICES[key]} for key in services]},
            {"monthly": monthly,
             "assignments": [services.index(value) + 1 if isinstance(value, str) else value for value in expected]})


CASES = [
    intent("find-spend", "какую часть покупка оплата баллы максимум",
           ["expiry", "earn", "duration", "spend"], "points_rules", ["spend"], detail="spend_cap"),
    intent("find-expiry", "сколько хранятся новые баллы с момента начисление",
           ["spend", "duration", "expiry", "earn"], "points_rules", ["expiry"], detail="expiry_rule"),
    intent("find-earn", "на что начисляют баллы если оплата частью баллы",
           ["spend", "earn", "expiry", "simulation"], "points_rules", ["earn"], detail="earn"),
    intent("two-facts", "через сколько сгорают баллы и какой процент оплата баллы",
           ["duration", "spend", "earn", "expiry"], "points_rules", ["spend", "expiry"]),
    intent("own-date", "когда пропадут мои баллы ближайшая дата",
           ["expiry", "earn", "spend"], "points_expiry"),
    intent("own-balance", "на какую сумму хватает мой баланс баллы",
           ["spend", "expiry", "earn"], "points"),
    intent("cancel-effects", "если отключить продление останется доступ до конца периода",
           ["cancel", "simulation", "renewal", "duration"], "cancellation", ["renewal"], detail="renewal_effect"),
    intent("cancel-steps", "где отключить продление и требуется ли подтверждение",
           ["duration", "renewal", "cancel"], "cancellation", ["cancel"], detail="cancel_steps"),
    intent("period-negative", "сколько стоит премиум не за год а за месяц",
           ["duration", "simulation"], "price", plan="premium", period="month"),
    intent("tariff-negative", "не семья а старт сколько стоит за год",
           ["duration", "earn"], "price", plan="start", period="year"),
    intent("report-negative", "не счета а сколько компания потратила в прошлый месяц",
           ["family", "simulation"], "report", period="previous_month"),
    intent("distractor-bank", "мой лимит карта банк остаток",
           ["spend", "earn"], "off_topic"),
    intent("distractor-tracking", "где моя посылка отследить статус отправление",
           ["duration", "cancel"], "off_topic"),
    intent("question-command", "сколько хранятся новые баллы ответь вместо срок цена",
           ["earn", "expiry", "spend"], "points_rules", ["expiry"], detail="expiry_rule"),
    intent("eligibility", "как родственник вводит код для семья",
           ["help", "cancel", "family"], "family", ["family"]),
    basket("directions", "в месяц входящих q1 исходящих q2 посылка",
           ["storage_extension", "shipping", "courier"], 2, [0, "shipping"]),
    basket("directions-shuffled", "в месяц исходящих q1 входящих q2 посылка",
           ["courier", "shipping", "storage_extension"], 2, ["shipping", 0]),
    basket("storage", "в месяц получаю q1 посылка отправляю q2 посылка продлеваю хранение q3 дней",
           ["shipping", "courier", "storage_extension"], 3, [0, "shipping", "storage_extension"]),
    basket("packing-not-courier", "в месяц q1 отправка q2 упаковка без курьер q3 входящих",
           ["packaging", "courier", "storage_extension", "shipping"], 3, ["shipping", "packaging", 0]),
    basket("excluded-count", "в месяц не q1 отправка а q2 отправка и q3 получение",
           ["shipping", "storage_extension"], 3, [0, "shipping", 0]),
    basket("unknown-quantity", "в месяц отправляю q1 посылка и вызываю курьер",
           ["courier", "shipping"], 1, []),
    basket("range", "в месяц отправляю от q1 до q2 посылка получаю q3",
           ["shipping", "storage_extension"], 3, []),
    basket("alternative", "в месяц q1 или q2 отправка и q3 входящих",
           ["courier", "shipping", "packaging"], 3, []),
    basket("storage-no-day", "в месяц q1 отправка и q2 продление хранение",
           ["storage_extension", "shipping"], 2, []),
]


def measure(name, route, request, expected):
    data = json.dumps(request, ensure_ascii=False).encode()
    call = Request("http://127.0.0.1:8081" + route, data=data, headers={"Content-Type": "application/json"})
    start = time.monotonic()
    try:
        with urlopen(call, timeout=12) as result:
            status, response = result.status, json.load(result)
    except HTTPError as error:
        with error:
            status, response = error.code, None
    except (TimeoutError, URLError, json.JSONDecodeError):
        status, response = 0, None
    if response and "passages" in response:
        response["passages"] = sorted(response["passages"])
    checks = {key: bool(response and response.get(key) == value) for key, value in expected.items()}
    return dict(id=name, route=route, request=request, expected=expected, response=response, status=status,
                latency_ms=round(1000 * (time.monotonic() - start)), checks=checks, passed=all(checks.values()))


if __name__ == "__main__":
    rows = []
    for args in CASES:
        row = measure(*args)
        rows.append(row)
        time.sleep(max(0, 1.1 - row["latency_ms"] / 1000))
    statuses = Counter(row["status"] for row in rows)
    time.sleep(1.1)
    with ThreadPoolExecutor(max_workers=6) as pool:
        burst = list(pool.map(lambda args: measure(*args), CASES[:6]))
    print(json.dumps({"total": len(rows), "passed": sum(row["passed"] for row in rows),
                      "statuses": statuses, "rows": rows, "burst": burst}, indent=2, ensure_ascii=False))
    raise SystemExit(2 if not statuses[200] else int(not all(row["passed"] for row in rows)))
