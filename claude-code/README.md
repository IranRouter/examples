# Claude Code with IranRouter

Claude Code uses the `/anthropic` base URL, not `/v1`.

```bash
export ANTHROPIC_BASE_URL="https://iranrouter.com/anthropic"
export ANTHROPIC_API_KEY="ir-..."
export ANTHROPIC_MODEL="anthropic/claude-sonnet-4.6"
claude
```

- The prefix is `/anthropic`, not `/v1`: Claude Code appends `/v1/messages` to the base URL itself.
- `ANTHROPIC_MODEL` must be a model ID from the [models page](https://iranrouter.com/en/models?utm_source=github&utm_medium=referral&utm_campaign=evergreen-examples-repo&utm_content=claude-code-models). Claude Code's own model names are not the catalogue's IDs.
- The free plan does not include this model: use a key set to pay-as-you-go (dashboard, **Keys**) with a topped-up wallet.

Full guide: [iranrouter.com/en/docs/guides/tools/claude-code](https://iranrouter.com/en/docs/guides/tools/claude-code?utm_source=github&utm_medium=referral&utm_campaign=evergreen-examples-repo&utm_content=claude-code-guide)

---

<div dir="rtl">

## اتصال Claude Code به ایران روتر (فارسی)

Claude Code از نشانی پایهٔ `/anthropic` استفاده می‌کند (نه `/v1`) و خودش `/v1/messages` را به انتهای آن اضافه می‌کند.

- مقدار `ANTHROPIC_MODEL` باید یکی از شناسه‌های دقیق صفحهٔ مدل‌ها باشد.
- این مدل در پلن رایگان نیست؛ از کلید اعتباری (پرداخت به‌ازای مصرف) با کیف پول شارژشده استفاده کنید.
- [راهنمای کامل فارسی](https://iranrouter.com/fa/docs/guides/tools/claude-code?utm_source=github&utm_medium=referral&utm_campaign=evergreen-examples-repo&utm_content=claude-code-guide-fa)

</div>
