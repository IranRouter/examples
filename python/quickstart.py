# pip install -r python/requirements.txt
# export IRANROUTER_API_KEY="ir-..."
from __future__ import annotations

import ipaddress
import os
from urllib.parse import urlparse

DEFAULT_BASE_URL = "https://iranrouter.com/v1"
DEFAULT_MODEL = "deepseek/deepseek-v4-flash:free"  # on a pay-as-you-go key, drop ":free"
DEFAULT_TIMEOUT_SECONDS = 30.0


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
        base_url=get_base_url(),  # instead of api.openai.com
        timeout=DEFAULT_TIMEOUT_SECONDS,
    )


def run_quickstart(client, model: str, prompt: str = "Hello! Introduce yourself.") -> str:
    resp = client.chat.completions.create(
        model=model,
        messages=[{"role": "user", "content": prompt}],
    )
    if not resp.choices:
        return ""
    return resp.choices[0].message.content or ""


if __name__ == "__main__":
    print(run_quickstart(create_client(), get_model()))
