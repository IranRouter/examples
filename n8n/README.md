# n8n with IranRouter

n8n connects to IranRouter through its own **OpenAI** credential. You only change the base URL.

1. In n8n, go to **Credentials** and create a credential of type **OpenAI**.
2. **API Key:** your `ir-...` key.
3. **Base URL:** `https://iranrouter.com/v1`
4. Save, then choose this credential in the **OpenAI Chat Model** and **AI Agent** nodes.
5. **Model:** the model's full ID, for example `deepseek/deepseek-v4-flash:free` on the free plan, or `deepseek/deepseek-v4-flash` (no `:free`) on a pay-as-you-go key.

If it does not work:

- Write the URL exactly: up to `/v1`, without `/chat/completions`.
- Test with an **HTTP Request** node: `POST https://iranrouter.com/v1/chat/completions` with the header `Authorization: Bearer ir-...`. If that works and the OpenAI node does not, the problem is the URL in the credential.
- In older n8n versions the Base URL field is on the node, not the credential.
- With the AI Agent and tools, pick a model that supports function calling.

Before leaving a workflow running, give it its own key with a daily budget: a broken loop can send hundreds of requests in minutes.

Full guide: [iranrouter.com/en/docs/guides/tools/n8n](https://iranrouter.com/en/docs/guides/tools/n8n?utm_source=github&utm_medium=referral&utm_campaign=evergreen-examples-repo&utm_content=n8n-guide)

---

<div dir="rtl">

## اتصال n8n به ایران‌روتر (فارسی)

از Credential رسمی **OpenAI** در n8n استفاده کنید و فقط `API Key` (`ir-...`) و `Base URL` (`https://iranrouter.com/v1` — بدون `/chat/completions`) را تنظیم کنید.

- برای جلوگیری از مصرف ناخواسته در حلقه‌های خطادار، برای هر workflow یک کلید جداگانه با سقف بودجهٔ روزانه بسازید.
- [راهنمای کامل فارسی](https://iranrouter.com/fa/docs/guides/tools/n8n?utm_source=github&utm_medium=referral&utm_campaign=evergreen-examples-repo&utm_content=n8n-guide-fa)

</div>
