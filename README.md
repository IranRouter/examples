<p align="center">
  <a href="https://iranrouter.github.io/"><img src="./assets/icon.svg" alt="IranRouter Examples" width="64" height="64"></a>
</p>

# IranRouter examples

Code examples for the [IranRouter](https://iranrouter.com/en?utm_source=github&utm_medium=referral&utm_campaign=evergreen-examples-repo&utm_content=readme-intro) API.

IranRouter speaks the OpenAI API. Any SDK or tool that works with OpenAI connects by changing two values, the **base URL** and the **key**, and then reaches GPT, Claude, Gemini, DeepSeek and hundreds of other models through one account. Billing is in Rial.

| Folder | What it shows |
|---|---|
| [`python/`](python) | Quickstart, streaming (with usage), list models, function calling (`openai` SDK) + offline unit tests |
| [`node/`](node) | Quickstart, streaming (with usage), list models, function calling (`openai` SDK) + offline `node:test` suite |
| [`go/`](go) | Zero-dependency Go client, quickstart, SSE streaming, list models, function calling + `httptest` race tests |
| [`claude-code/`](claude-code) | Claude Code through the `/anthropic` base URL |
| [`n8n/`](n8n) | n8n's OpenAI credential pointed at IranRouter |

## Before you start

1. Sign in at [iranrouter.com](https://iranrouter.com/en?utm_source=github&utm_medium=referral&utm_campaign=evergreen-examples-repo&utm_content=readme-sign-in) with an Iranian mobile number. No foreign card is needed.
2. In the dashboard, open **Keys** and create a key. It starts with `ir-` and is shown only once.
3. Put it in an environment variable (see [`.env.example`](.env.example)), never in your code:

```bash
export IRANROUTER_API_KEY="ir-..."
```

## Quick check with curl

```bash
curl https://iranrouter.com/v1/chat/completions \
  -H "Authorization: Bearer $IRANROUTER_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "deepseek/deepseek-v4-flash:free",
    "messages": [{"role": "user", "content": "Hello! Introduce yourself."}]
  }'
```

Then open **Usage** in the dashboard: the request should be there with its model, tokens and cost. If it is not, the base URL was not changed.

## Base URLs

| Client | Base URL |
|---|---|
| OpenAI SDK and OpenAI-compatible tools | `https://iranrouter.com/v1` |
| Claude Code and Anthropic-format SDKs | `https://iranrouter.com/anthropic` |

## Free plan

A new account starts on the free plan, which includes only some models. The examples use `deepseek/deepseek-v4-flash:free`, a model the free plan includes, so they run on a new account.

On a paid key (pay-as-you-go), use the same ID without `:free` (`deepseek/deepseek-v4-flash`) or any other model; a pay-as-you-go key gets `403` with `model_plan_only` for a `:free` ID.

Run [`python/list_models.py`](python/list_models.py), [`node/list_models.mjs`](node/list_models.mjs), or [`go/cmd/list-models`](go/cmd/list-models) to see exactly which models your key can call. A `403` with `model_not_in_free_tier` means the model is not in your plan: buy a plan, or set the key to pay-as-you-go and top up the wallet.

## Tests & CI

- **Default CI ([`.github/workflows/ci.yml`](.github/workflows/ci.yml)):** Runs **100% offline** with mock clients and `httptest`, plus `gitleaks` secret scanning, `ruff`, `go vet`, `go test -race`, and `govulncheck`. **Zero API cost.**
- **Manual live smoke test ([`.github/workflows/live-smoke.yml`](.github/workflows/live-smoke.yml)):** Strictly opt-in via `workflow_dispatch`. Add secret `IRANROUTER_API_KEY` (and optional variable `IRANROUTER_TEXT_MODEL`) in repository settings before running manually.

```bash
# Python
python3 -m unittest discover -s python/tests -v

# Node.js
cd node && npm test

# Go
cd go && go test -race -count=1 -v ./...
```

## Documentation

- [Quickstart](https://iranrouter.com/en/docs/quickstart?utm_source=github&utm_medium=referral&utm_campaign=evergreen-examples-repo&utm_content=readme-quickstart-en)
- [Models and model IDs](https://iranrouter.com/en/docs/models?utm_source=github&utm_medium=referral&utm_campaign=evergreen-examples-repo&utm_content=readme-models-en)
- [Connecting tools](https://iranrouter.com/en/docs/guides/tools?utm_source=github&utm_medium=referral&utm_campaign=evergreen-examples-repo&utm_content=readme-tools-en): Cursor, Codex, LangChain, Open WebUI and more
- [Errors](https://iranrouter.com/en/docs/errors?utm_source=github&utm_medium=referral&utm_campaign=evergreen-examples-repo&utm_content=readme-errors-en)

The only official IranRouter website is [iranrouter.com](https://iranrouter.com/en?utm_source=github&utm_medium=referral&utm_campaign=evergreen-examples-repo&utm_content=readme-official-site).

---

<div dir="rtl">

## فارسی

این مخزن نمونه‌کدهای رسمی اتصال به API ایران روتر است: **Python**، **Node.js**، **Go**، **Claude Code** و **n8n**.

ایران روتر با API و SDK رسمی OpenAI سازگار است. فقط دو مقدار را عوض کنید: نشانی پایه (`https://iranrouter.com/v1`) و کلید (`ir-...`). کد شما بی‌تغییر به GPT، Claude، Gemini، DeepSeek و صدها مدل دیگر وصل می‌شود. پرداخت ریالی است و کارت ارزی لازم نیست.

| پوشه | محتوا |
|---|---|
| [`python/`](python) | شروع سریع، استریم SSE (همراه با مصرف توکن)، لیست مدل‌ها، Function Calling و تست‌های واحد آفلاین |
| [`node/`](node) | شروع سریع، استریم SSE، لیست مدل‌ها، Function Calling و تست‌های `node:test` آفلاین |
| [`go/`](go) | کلاینت Go بدون وابستگی خارجی، شروع سریع، استریم، لیست مدل‌ها، Function Calling و تست‌های `-race` |
| [`claude-code/`](claude-code) | راهنمای اتصال Claude Code با آدرس پایه `/anthropic` |
| [`n8n/`](n8n) | راهنمای اتصال n8n به ایران روتر |

### تست و CI بدون هزینه

- **CI پیش‌فرض** کاملاً آفلاین و با Mock / `httptest` اجرا می‌شود و هیچ هزینه‌ای روی حساب ایجاد نمی‌کند. همچنین اسکن نشت کلید (`gitleaks`)، بررسی کیفیت کد (`ruff`، `go vet`، `-race`) و بررسی آسیب‌پذیری (`govulncheck`) روی هر Push و PR انجام می‌شود.
- **تست زندهٔ دستی** فقط با اجرای دستی شما (`workflow_dispatch`) و پس از ثبت Secret با نام `IRANROUTER_API_KEY` (و متغیر اختیاری `IRANROUTER_TEXT_MODEL`) فعال می‌شود.

### مستندات

- [شروع سریع، فارسی](https://iranrouter.com/fa/docs/quickstart?utm_source=github&utm_medium=referral&utm_campaign=evergreen-examples-repo&utm_content=readme-quickstart-fa)
- [فهرست مدل‌ها](https://iranrouter.com/fa/models?utm_source=github&utm_medium=referral&utm_campaign=evergreen-examples-repo&utm_content=readme-models-fa)
- [اتصال Claude Code](https://iranrouter.com/fa/docs/guides/tools/claude-code?utm_source=github&utm_medium=referral&utm_campaign=evergreen-examples-repo&utm_content=readme-claude-code-fa)
- [اتصال n8n](https://iranrouter.com/fa/docs/guides/tools/n8n?utm_source=github&utm_medium=referral&utm_campaign=evergreen-examples-repo&utm_content=readme-n8n-fa)

تنها سایت رسمی برند ایران روتر **iranrouter.com** می‌باشد.

</div>

## Contributing & Security

See [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md).

## License

MIT. See [LICENSE](LICENSE).
