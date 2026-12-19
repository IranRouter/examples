# Contributing

Thanks for helping improve the IranRouter examples!

## Guidelines

1. **Test-Driven & Offline CI:** Add or update unit tests using mocks / `httptest` so `CI` runs fast, safely, and with zero API cost.
2. **Never commit secrets:** Use `ir-...` placeholders and `.env.example`.
3. **Keep examples clear:** Each script should stay focused on one concept and remain easy to read.
4. **HTTPS by default:** Validate custom base URLs so API keys are never sent over plain HTTP to remote hosts.
5. **Run checks locally before opening a PR:**
   - Python: `python3 -m unittest discover -s python/tests -v`
   - Node.js: `cd node && npm test`
   - Go: `cd go && gofmt -l . && go vet ./... && go test -race -count=1 ./... && go build ./...`

---

<div dir="rtl">

## مشارکت (فارسی)

از مشارکت شما در بهبود نمونه‌کدهای ایران‌روتر سپاسگزاریم.

- برای هر تغییر یا مثال جدید، تست واحد **آفلاین** (با Mock یا `httptest`) اضافه کنید تا CI بدون نیاز به کلید API و بدون هزینه اجرا شود.
- هرگز کلید واقعی `ir-` در کد یا Pull Request قرار ندهید؛ فقط از `.env.example` و مقدار نمونهٔ `ir-...` استفاده کنید.
- مثال‌ها را ساده، خوانا و روی یک موضوع مشخص متمرکز نگه دارید.
- قبل از ارسال PR، تست‌های Python، Node.js و Go را طبق دستورهای بالا اجرا کنید.

</div>
