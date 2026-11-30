import unittest
from subprocess import CompletedProcess
from unittest.mock import patch

from evaluate_consultation import attach_provider_events, chat_payload, docker_time, grade, passed


class EvaluationTest(unittest.TestCase):
    def test_parses_docker_nanoseconds_with_python_310(self):
        expected = docker_time("2026-11-30T17:35:29.038838+00:00")
        self.assertEqual(docker_time("2026-11-30T17:35:29.038838077Z"), expected)
        self.assertEqual(docker_time("2026-11-30T17:35:29.038838077+00:00"), expected)

    def test_requires_all_facts_and_exact_sources(self):
        case = {"sources": ["/terms#points-rules"], "forbid": [r"40%"]}
        facts = [r"30%", r"шесть календарных месяцев"]
        answer = {"kind": "answer", "text": "До 30%. Срок — шесть календарных месяцев.",
                  "sources": [{"url": "/terms#points-rules", "title": "Баллы"}]}
        self.assertTrue(passed(grade(case, 200, answer, facts)))
        self.assertFalse(passed(grade(case, 200, {**answer, "text": "До 30%."}, facts)))
        self.assertFalse(passed(grade(case, 200, {**answer, "text": answer["text"] + " До 40%."}, facts)))
        sources = [*answer["sources"], {"url": "/terms#offer", "title": "Оферта"}]
        self.assertFalse(passed(grade(case, 200, {**answer, "sources": sources}, facts)))

    def test_passes_context_that_the_widget_would_send(self):
        case = {"question": "А за год?"}
        self.assertNotIn("previous_topic", chat_payload(case, None, {"topic": "offer"}))
        payload = chat_payload(case, None, {"topic": "price", "plans": ["family", "premium"]})
        self.assertEqual(payload["previous_plans"], ["family", "premium"])
        self.assertEqual(payload["previous_topic"], "price")

    def test_correlates_provider_status_with_each_request(self):
        start = docker_time("2026-11-30T17:35:29Z")
        rows = [{"start": start + offset, "end": start + offset + 0.5} for offset in (0, 2, 4)]
        access = ('2026-11-30T17:35:29.038838077Z INFO:  host "POST /classify HTTP/1.1" 200 OK\n'
                  '2026-11-30T17:35:31.038838077Z INFO:  host "POST /classify-basket HTTP/1.1" 503\n')
        error = "2026-11-30T17:35:31.038800077Z gigachat network_error\n"
        with patch("evaluate_consultation.subprocess.run", return_value=CompletedProcess([], 0, access, error)):
            attach_provider_events(rows, "test-container")
        self.assertEqual([row["model"] for row in rows], ["responded", "failed", "no_call"])


if __name__ == "__main__":
    unittest.main()
