# pip install -r python/requirements.txt
# export IRANROUTER_API_KEY="ir-..."
from __future__ import annotations

import ipaddress
import json
import os
from collections.abc import Callable
from typing import Any
from urllib.parse import urlparse

DEFAULT_BASE_URL = "https://iranrouter.com/v1"
DEFAULT_MODEL = "deepseek/deepseek-v4-flash:free"  # pick a model that supports tool calling
DEFAULT_TIMEOUT_SECONDS = 30.0

DEMO_TOOLS = [
    {
        "type": "function",
        "function": {
            "name": "get_weather",
            "description": "Get sample current weather for a city (demo data).",
            "parameters": {
                "type": "object",
                "properties": {
                    "city": {"type": "string", "description": "City name"},
                },
                "required": ["city"],
            },
        },
    }
]


def _is_loopback(hostname: str | None) -> bool:
    if not hostname:
        return False
    if hostname.lower() == "localhost":
        return True
    try:
        return ipaddress.ip_address(hostname).is_loopback
    except ValueError:
        return False


def get_api_key() -> str:
    api_key = os.environ.get("IRANROUTER_API_KEY", "").strip()
    if not api_key:
        raise ValueError("IRANROUTER_API_KEY is required")
    return api_key


def get_base_url() -> str:
    raw = os.environ.get("IRANROUTER_BASE_URL", DEFAULT_BASE_URL).strip() or DEFAULT_BASE_URL
    parsed = urlparse(raw)
    if not parsed.netloc:
        raise ValueError("Invalid IRANROUTER_BASE_URL: missing host")
    if parsed.username or parsed.password:
        raise ValueError("Invalid IRANROUTER_BASE_URL: embedded credentials are not allowed")
    scheme = parsed.scheme.lower()
    if scheme == "http" and not _is_loopback(parsed.hostname):
        raise ValueError("IRANROUTER_BASE_URL must use HTTPS (HTTP is only allowed for loopback hosts)")
    if scheme not in {"http", "https"}:
        raise ValueError("IRANROUTER_BASE_URL must use HTTPS (HTTP is only allowed for loopback hosts)")
    return f"{scheme}://{parsed.netloc}{parsed.path.rstrip('/')}"


def get_model() -> str:
    return os.environ.get("IRANROUTER_MODEL", DEFAULT_MODEL).strip() or DEFAULT_MODEL


def create_client():
    from openai import OpenAI

    return OpenAI(
        api_key=get_api_key(),
        base_url=get_base_url(),
        timeout=DEFAULT_TIMEOUT_SECONDS,
    )


def get_weather_demo(city: str) -> dict[str, Any]:
    """Demo stub — replace with a real weather API in production."""
    return {"city": city, "temp_c": 22, "condition": "sunny", "demo": True}


def run_tool_loop(
    client,
    model: str,
    prompt: str,
    tool_handlers: dict[str, Callable[..., Any]],
    tools: list[dict[str, Any]] | None = None,
    max_turns: int = 4,
) -> str:
    if max_turns <= 0:
        raise ValueError("max_turns must be positive")

    messages: list[dict[str, Any]] = [{"role": "user", "content": prompt}]
    active_tools = DEMO_TOOLS if tools is None else tools

    for _ in range(max_turns):
        resp = client.chat.completions.create(
            model=model,
            messages=messages,
            tools=active_tools,
        )
        if not resp.choices:
            return ""

        msg = resp.choices[0].message
        tool_calls = getattr(msg, "tool_calls", None) or []
        if not tool_calls:
            return msg.content or ""

        messages.append(
            {
                "role": "assistant",
                "content": msg.content,
                "tool_calls": [
                    {
                        "id": tc.id,
                        "type": "function",
                        "function": {
                            "name": tc.function.name,
                            "arguments": tc.function.arguments,
                        },
                    }
                    for tc in tool_calls
                ],
            }
        )

        for tc in tool_calls:
            name = tc.function.name
            if name not in tool_handlers:
                raise ValueError(f"Unknown tool requested: {name!r}")
            try:
                args = json.loads(tc.function.arguments)
            except json.JSONDecodeError as exc:
                raise ValueError(f"Invalid JSON arguments for tool {name!r}") from exc
            if not isinstance(args, dict):
                raise ValueError(f"Tool arguments for {name!r} must be a JSON object")

            try:
                result = tool_handlers[name](**args)
            except TypeError as exc:
                raise ValueError(f"Invalid arguments for tool {name!r}: {exc}") from exc
            messages.append(
                {
                    "role": "tool",
                    "tool_call_id": tc.id,
                    "content": json.dumps(result, ensure_ascii=False),
                }
            )

    raise RuntimeError(f"Exceeded max_turns ({max_turns}) without a final assistant reply")


if __name__ == "__main__":
    reply = run_tool_loop(
        client=create_client(),
        model=get_model(),
        prompt="What is the weather in Tehran right now?",
        tool_handlers={"get_weather": get_weather_demo},
    )
    print(reply)
