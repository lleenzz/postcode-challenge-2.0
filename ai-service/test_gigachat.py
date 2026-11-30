import json
import ssl
import time
import unittest
from urllib.error import HTTPError, URLError

from pydantic import ValidationError

from app import BasketRequest, ClassifyRequest
from gigachat import BasketSelection, CHAT_URL, OAUTH_URL, GigaChat, Intent


class ProviderTest(unittest.TestCase):
    def test_basket_uses_catalog_and_quantity_references(self):
        basket = {
            "question": "отправляю q1 получаю q2",
            "services": {1: {"code": "shipping", "name": "Отправление посылки"}},
            "quantity_count": 2,
        }
        with self.assertRaises(ValidationError):
            BasketRequest(text="отправляю 5", services=list(basket["services"].values()), quantity_count=1)

        def post(url, _headers, data):
            if url == OAUTH_URL:
                return {"access_token": "demo-token", "expires_at": int(time.time() + 1800)}
            messages = json.loads(data)["messages"]
            self.assertEqual(json.loads(messages[1]["content"])["question"], basket["question"])
            self.assertIn("обычное получение не относятся к отправке", messages[0]["content"])
            return {"choices": [{"message": {"content": '{"assignments":[1,0],"monthly":true}'}}]}

        result = GigaChat("demo", "GIGACHAT_API_PERS", post).classify(basket["question"], basket=basket)
        self.assertEqual(result, BasketSelection(assignments=[1, 0], monthly=True))
        with self.assertRaises(ValidationError):
            BasketSelection.model_validate_json('{"assignments":[true,0],"monthly":true}')

    def test_schema_and_token_cache(self):
        calls = []

        def post(url, headers, data):
            calls.append(url)
            if url == OAUTH_URL:
                self.assertEqual(data, b"scope=GIGACHAT_API_PERS")
                self.assertEqual(headers["Authorization"], "Basic demo")
                return {"access_token": "demo-token", "expires_at": int(time.time() + 1800) * 1000}
            self.assertEqual(url, CHAT_URL)
            self.assertEqual(headers["Authorization"], "Bearer demo-token")
            payload = json.loads(data)
            self.assertEqual(payload["messages"][1], {"role": "user", "content": "отменить подписку"})
            self.assertEqual(payload["max_tokens"], 200)
            self.assertNotIn("functions", payload)
            self.assertIn('{"intent":"offer"', payload["messages"][0]["content"])
            self.assertNotIn("additionalProperties", payload["messages"][0]["content"])
            content = '{"intent":"cancellation"}'
            if len(calls) == 3:
                content = f"```json\n{content}\n```"
            return {"choices": [{"message": {"content": content}}]}

        provider = GigaChat("demo", "GIGACHAT_API_PERS", post)
        self.assertEqual(provider.classify("отменить подписку").intent, "cancellation")
        self.assertIsNone(provider.classify("отменить подписку"))
        provider.next_request = 0
        self.assertEqual(provider.classify("отменить подписку").intent, "cancellation")
        self.assertEqual(calls, [OAUTH_URL, CHAT_URL, CHAT_URL])

    def test_grounded_request(self):
        def post(url, _headers, data):
            if url == OAUTH_URL:
                return {"access_token": "demo-token", "expires_at": int(time.time() + 1800)}
            payload = json.loads(data)
            self.assertEqual(json.loads(payload["messages"][1]["content"]), {
                "question": "срок подписка",
                "passages": {"1": "Подписка оформляется на месяц."},
            })
            return {"choices": [{"message": {"content": '{"intent":"offer","passages":[1]}'}}]}

        result = GigaChat("demo", "GIGACHAT_API_PERS", post).classify(
            "срок подписка", ["Подписка оформляется на месяц."]
        )
        self.assertEqual(result.passages, [1])

    def test_scope_and_points_intents(self):
        for intent in ("off_topic", "points", "points_rules", "unclear"):
            with self.subTest(intent=intent):
                result = Intent.model_validate_json(json.dumps({"intent": intent, "passages": []}))
                self.assertEqual(result.intent, intent)
                self.assertEqual(result.passages, [])

    def test_subscription_duration_is_not_a_report_period(self):
        duration = Intent.model_validate_json('{"intent":"duration","period":"month","passages":[1]}')
        self.assertEqual(duration.period, "")
        self.assertEqual(duration.passages, [1])
        price = Intent.model_validate_json('{"intent":"price","period":"month","plan":"pro"}')
        self.assertEqual((price.period, price.plan), ("month", "pro"))
        report = Intent.model_validate_json('{"intent":"report","period":"month","detail":null}')
        self.assertEqual((report.period, report.detail), ("", ""))
        result = Intent.model_validate_json('{"intent":"points_rules","detail":"unsupported","passages":[1]}')
        self.assertEqual((result.detail, result.passages), ("", [1]))

    def test_provider_failure_and_invalid_model_output(self):
        failures = [
            TimeoutError("private payload"),
            HTTPError(CHAT_URL, 402, "quota", {}, None),
            HTTPError(CHAT_URL, 429, "limit", {}, None),
            '{"intent":"refund","amount":42}',
            '```json\n{"properties":{"intent":{"enum":["offer"]}},"type":"object"}\n```',
            '{"intent":"offer","url":"https://invalid.example"}',
        ]
        for failure in failures:
            with self.subTest(failure=type(failure).__name__):
                def post(url, _headers, _data):
                    if url == OAUTH_URL:
                        return {"access_token": "demo-token", "expires_at": int(time.time() + 1800)}
                    if isinstance(failure, Exception):
                        raise failure
                    return {"choices": [{"message": {"content": failure}}]}

                provider = GigaChat("demo", "GIGACHAT_API_PERS", post)
                self.assertIsNone(provider.classify("тариф"))
                if isinstance(failure, HTTPError):
                    self.assertGreater(provider.next_request - time.monotonic(), 55)

    def test_tls_failure_logs_reason_without_exception_details(self):
        def post(*_args):
            raise URLError(ssl.SSLCertVerificationError("private details"))

        provider = GigaChat("demo", "GIGACHAT_API_PERS", post)
        with self.assertLogs("consultation", level="WARNING") as logs:
            self.assertIsNone(provider.classify("тариф"))
        self.assertEqual(logs.output, ["WARNING:consultation:gigachat tls_certificate_verification_failed"])

    def test_missing_key(self):
        def post(*_args):
            self.fail("missing key should skip outbound requests")

        self.assertIsNone(GigaChat("", "GIGACHAT_API_PERS", post).classify("тариф"))

    def test_input_contract(self):
        self.assertEqual(ClassifyRequest(text="отменить тариф").text, "отменить тариф")
        for data in (
            {"text": "тариф", "history": "старый вопрос"},
            {"text": "тариф 12345"},
            {"text": "тариф\nотмена"},
            {"text": ""},
        ):
            with self.subTest(data=data), self.assertRaises(ValidationError):
                ClassifyRequest(**data)


if __name__ == "__main__":
    unittest.main()
