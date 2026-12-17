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
