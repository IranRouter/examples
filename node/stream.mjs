// npm install (inside node/)
// export IRANROUTER_API_KEY="ir-..."
import path from "node:path";
import { pathToFileURL } from "node:url";
import { DEFAULT_MODEL, createClient, getModel } from "./quickstart.mjs";

export async function runStream({
  client,
  model = DEFAULT_MODEL,
  prompt = "Write a short story in two sentences.",
  onDelta = (text) => process.stdout.write(text),
}) {
  const stream = await client.chat.completions.create({
    model,
    messages: [{ role: "user", content: prompt }],
    stream: true,
    stream_options: { include_usage: true }, // the last chunk carries token counts and cost
  });

  let usage = null;
  for await (const chunk of stream) {
    if (chunk.usage) {
      usage = chunk.usage;
    }
    const delta = chunk.choices?.[0]?.delta?.content;
    if (delta) {
      onDelta(delta);
    }
  }
  return usage;
}

const isMain =
  process.argv[1] &&
  import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href;

if (isMain) {
  const client = await createClient();
  const usage = await runStream({ client, model: getModel() });
  process.stdout.write("\n");
  if (usage) {
    console.error(
      `tokens: prompt=${usage.prompt_tokens} completion=${usage.completion_tokens} total=${usage.total_tokens}`,
    );
  }
}
