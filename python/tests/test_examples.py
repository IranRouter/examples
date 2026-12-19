"""Offline unit tests for the IranRouter Python examples.

Uses only the Python standard library and fake clients so CI never requires
an API key or makes paid network requests.
"""

from __future__ import annotations

import io
import os
import sys
import unittest
from contextlib import redirect_stdout
from pathlib import Path
from types import SimpleNamespace
from unittest import mock

PYTHON_DIR = Path(__file__).resolve().parent.parent
if str(PYTHON_DIR) not in sys.path:
    sys.path.insert(0, str(PYTHON_DIR))

import function_calling
import list_models
import quickstart
import stream


class FakeCompletions:
    def __init__(self, handler):
        self._handler = handler
        self.calls = []

    def create(self, **kwargs):
        self.calls.append(kwargs)
        return self._handler(**kwargs)


class FakeModels:
    def __init__(self, ids):
        self._ids = ids

    def list(self):
        return [SimpleNamespace(id=model_id) for model_id in self._ids]


class FakeClient:
    def __init__(self, completion_handler=None, model_ids=None):
        self.chat = SimpleNamespace(completions=FakeCompletions(completion_handler))
        self.models = FakeModels(model_ids or [])


class ConfigValidationTests(unittest.TestCase):
    def test_missing_api_key_raises_value_error(self):
        with (
            mock.patch.dict(os.environ, {"IRANROUTER_API_KEY": ""}, clear=False),
            self.assertRaises(ValueError),
        ):
            quickstart.get_api_key()

    def test_whitespace_api_key_raises_value_error(self):
        with (
            mock.patch.dict(os.environ, {"IRANROUTER_API_KEY": "   "}, clear=False),
            self.assertRaises(ValueError),
        ):
            quickstart.get_api_key()

    def test_insecure_http_base_url_rejected(self):
        with (
            mock.patch.dict(
                os.environ,
                {"IRANROUTER_BASE_URL": "http://example.com/v1"},
                clear=False,
            ),
            self.assertRaises(ValueError),
        ):
            quickstart.get_base_url()

    def test_base_url_with_credentials_rejected(self):
        with (
            mock.patch.dict(
                os.environ,
                {"IRANROUTER_BASE_URL": "https://user:pass@iranrouter.com/v1"},
                clear=False,
            ),
            self.assertRaises(ValueError),
        ):
            quickstart.get_base_url()

    def test_loopback_http_base_url_allowed(self):
        for url in (
            "http://127.0.0.1:8080/v1",
            "http://localhost:8080/v1",
            "http://[::1]:8080/v1",
        ):
            with mock.patch.dict(os.environ, {"IRANROUTER_BASE_URL": url}, clear=False):
                self.assertEqual(quickstart.get_base_url(), url)

    def test_trailing_slash_trimmed(self):
        with mock.patch.dict(
            os.environ,
            {"IRANROUTER_BASE_URL": "https://iranrouter.com/v1///"},
            clear=False,
        ):
            self.assertEqual(quickstart.get_base_url(), "https://iranrouter.com/v1")


class QuickstartTests(unittest.TestCase):
    def test_returns_message_content(self):
        fake = FakeClient(
            completion_handler=lambda **_: SimpleNamespace(
                choices=[SimpleNamespace(message=SimpleNamespace(content="Salam!"))]
            )
        )
        result = quickstart.run_quickstart(client=fake, model="deepseek/deepseek-v4-flash:free")
        self.assertEqual(result, "Salam!")
        self.assertEqual(fake.chat.completions.calls[0]["model"], "deepseek/deepseek-v4-flash:free")

    def test_handles_empty_choices(self):
        fake = FakeClient(completion_handler=lambda **_: SimpleNamespace(choices=[]))
        self.assertEqual(quickstart.run_quickstart(client=fake, model="m"), "")


class StreamTests(unittest.TestCase):
    def test_streams_text_and_captures_usage(self):
        chunks = [
            SimpleNamespace(choices=[SimpleNamespace(delta=SimpleNamespace(content="Hello "))], usage=None),
            SimpleNamespace(choices=[SimpleNamespace(delta=SimpleNamespace(content=None))], usage=None),
            SimpleNamespace(choices=[SimpleNamespace(delta=SimpleNamespace(content="world"))], usage=None),
            SimpleNamespace(
                choices=[],
                usage=SimpleNamespace(prompt_tokens=5, completion_tokens=2, total_tokens=7),
            ),
        ]
        fake = FakeClient(completion_handler=lambda **_: iter(chunks))
        buf = io.StringIO()
        with redirect_stdout(buf):
            usage = stream.run_stream(client=fake, model="m", prompt="Hi")

        self.assertEqual(buf.getvalue(), "Hello world\n")
        self.assertEqual(usage.total_tokens, 7)
        self.assertTrue(fake.chat.completions.calls[0]["stream"])
        self.assertEqual(
            fake.chat.completions.calls[0]["stream_options"],
            {"include_usage": True},
        )


class ListModelsTests(unittest.TestCase):
    def test_returns_sorted_unique_model_ids(self):
        fake = FakeClient(model_ids=["z/model", "a/model", "a/model"])
        self.assertEqual(list_models.fetch_model_ids(client=fake), ["a/model", "z/model"])


class FunctionCallingTests(unittest.TestCase):
    def test_executes_tool_call_and_returns_final_answer(self):
        calls = {"count": 0}

        def handler(**kwargs):
            calls["count"] += 1
            if calls["count"] == 1:
                tool_call = SimpleNamespace(
                    id="call_1",
                    function=SimpleNamespace(name="get_weather", arguments='{"city":"Tehran"}'),
                )
                return SimpleNamespace(
                    choices=[
                        SimpleNamespace(
                            message=SimpleNamespace(
                                role="assistant",
                                content=None,
                                tool_calls=[tool_call],
                            )
                        )
                    ]
                )
            tool_msg = kwargs["messages"][-1]
            self.assertEqual(tool_msg["role"], "tool")
            self.assertEqual(tool_msg["tool_call_id"], "call_1")
            return SimpleNamespace(
                choices=[
                    SimpleNamespace(
                        message=SimpleNamespace(
                            role="assistant",
                            content="Tehran is sunny (22C).",
                            tool_calls=None,
                        )
                    )
                ]
            )

        fake = FakeClient(completion_handler=handler)
        answer = function_calling.run_tool_loop(
            client=fake,
            model="m",
            prompt="Weather in Tehran?",
            tool_handlers={"get_weather": lambda city: {"city": city, "temp_c": 22}},
            max_turns=3,
        )
        self.assertEqual(answer, "Tehran is sunny (22C).")

    def test_rejects_unknown_tool(self):
        def handler(**_):
            tool_call = SimpleNamespace(
                id="call_x",
                function=SimpleNamespace(name="delete_everything", arguments="{}"),
            )
            return SimpleNamespace(
                choices=[
                    SimpleNamespace(
                        message=SimpleNamespace(
                            role="assistant",
                            content=None,
                            tool_calls=[tool_call],
                        )
                    )
                ]
            )

        fake = FakeClient(completion_handler=handler)
        with self.assertRaises(ValueError):
            function_calling.run_tool_loop(
                client=fake,
                model="m",
                prompt="Danger",
                tool_handlers={"get_weather": lambda city: {}},
                max_turns=2,
            )

    def test_enforces_max_turns(self):
        def handler(**_):
            tool_call = SimpleNamespace(
                id="call_loop",
                function=SimpleNamespace(name="get_weather", arguments='{"city":"Shiraz"}'),
            )
            return SimpleNamespace(
                choices=[
                    SimpleNamespace(
                        message=SimpleNamespace(
                            role="assistant",
                            content=None,
                            tool_calls=[tool_call],
                        )
                    )
                ]
            )

        fake = FakeClient(completion_handler=handler)
        with self.assertRaises(RuntimeError):
            function_calling.run_tool_loop(
                client=fake,
                model="m",
                prompt="Loop forever",
                tool_handlers={"get_weather": lambda city: {"city": city}},
                max_turns=2,
            )

    def test_rejects_invalid_json_arguments(self):
        def handler(**_):
            tool_call = SimpleNamespace(
                id="call_bad",
                function=SimpleNamespace(name="get_weather", arguments="{bad-json"),
            )
            return SimpleNamespace(
                choices=[
                    SimpleNamespace(
                        message=SimpleNamespace(
                            role="assistant",
                            content=None,
                            tool_calls=[tool_call],
                        )
                    )
                ]
            )

        fake = FakeClient(completion_handler=handler)
        with self.assertRaises(ValueError):
            function_calling.run_tool_loop(
                client=fake,
                model="m",
                prompt="Bad args",
                tool_handlers={"get_weather": lambda city: {"city": city}},
                max_turns=2,
            )

    def test_rejects_non_object_json_arguments(self):
        def handler(**_):
            tool_call = SimpleNamespace(
                id="call_list",
                function=SimpleNamespace(name="get_weather", arguments='["Tehran"]'),
            )
            return SimpleNamespace(
                choices=[
                    SimpleNamespace(
                        message=SimpleNamespace(
                            role="assistant",
                            content=None,
                            tool_calls=[tool_call],
                        )
                    )
                ]
            )

        fake = FakeClient(completion_handler=handler)
        with self.assertRaises(TypeError):
            function_calling.run_tool_loop(
                client=fake,
                model="m",
                prompt="Non-object args",
                tool_handlers={"get_weather": lambda city: {"city": city}},
                max_turns=2,
            )

    def test_rejects_unexpected_tool_kwargs(self):
        def handler(**_):
            tool_call = SimpleNamespace(
                id="call_kwargs",
                function=SimpleNamespace(
                    name="get_weather",
                    arguments='{"city":"Tehran","unexpected":true}',
                ),
            )
            return SimpleNamespace(
                choices=[
                    SimpleNamespace(
                        message=SimpleNamespace(
                            role="assistant",
                            content=None,
                            tool_calls=[tool_call],
                        )
                    )
                ]
            )

        fake = FakeClient(completion_handler=handler)
        with self.assertRaises(ValueError):
            function_calling.run_tool_loop(
                client=fake,
                model="m",
                prompt="Unexpected kwargs",
                tool_handlers={"get_weather": lambda city: {"city": city}},
                max_turns=2,
            )


if __name__ == "__main__":
    unittest.main()
