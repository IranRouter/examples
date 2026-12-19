# Go examples for IranRouter

Zero-dependency Go examples using only the standard library (`net/http`, `encoding/json`, `bufio`, `context`). This avoids third-party module proxy issues and keeps the dependency surface minimal.

> Prefer an SDK? The official [`openai-go`](https://github.com/openai/openai-go) SDK also works by pointing its base URL to `https://iranrouter.com/v1`.

## Run

```bash
export IRANROUTER_API_KEY="ir-..."

cd go
go run ./cmd/quickstart
go run ./cmd/stream
go run ./cmd/list-models
go run ./cmd/function-calling
```

Optional environment variables:

- `IRANROUTER_BASE_URL` (default: `https://iranrouter.com/v1`)
- `IRANROUTER_MODEL` (default: `deepseek/deepseek-v4-flash:free`; on a pay-as-you-go key, omit `:free`)

## Test offline (no API key, zero cost)

```bash
cd go
go test -race -count=1 -v ./...
```

---

<div dir="rtl">

## مثال‌های Go برای ایران روتر

این پوشه شامل نمونه‌کدهای Go **بدون هیچ وابستگی خارجی** (فقط با کتابخانهٔ استاندارد Go) است؛ بنابراین حتی بدون نیاز به پروکسی دانلود پکیج هم اجرا و تست می‌شوند.

- `cmd/quickstart` — اولین درخواست چت
- `cmd/stream` — دریافت استریم بلادرنگ SSE همراه با تعداد توکن‌ها
- `cmd/list-models` — دریافت لیست مدل‌های قابل دسترس برای کلید شما
- `cmd/function-calling` — حلقهٔ کامل ابزار و فراخوانی تابع (Function Calling)

</div>
