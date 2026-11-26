import json
import time
import unittest
from urllib.error import HTTPError

from pydantic import ValidationError

from app import ClassifyRequest
from gigachat import CHAT_URL, OAUTH_URL, GigaChat


class ProviderTest(unittest.TestCase):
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
            self.assertEqual(payload["max_tokens"], 96)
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
