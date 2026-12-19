// npm install (inside node/)
// export IRANROUTER_API_KEY="ir-..."
import path from "node:path";
import { pathToFileURL } from "node:url";
import { DEFAULT_MODEL, createClient, getModel } from "./quickstart.mjs";

export const DEMO_TOOLS = [
  {
    type: "function",
    function: {
      name: "get_weather",
      description: "Get sample current weather for a city (demo data).",
      parameters: {
        type: "object",
        properties: {
          city: { type: "string", description: "City name" },
        },
        required: ["city"],
      },
    },
  },
];

export function getWeatherDemo({ city }) {
  // Demo stub — replace with a real weather API in production.
  return { city, temp_c: 22, condition: "sunny", demo: true };
}

export async function runToolLoop({
  client,
  model = DEFAULT_MODEL,
  prompt,
  toolHandlers,
  tools = DEMO_TOOLS,
  maxTurns = 4,
}) {
  if (maxTurns <= 0) {
    throw new Error("maxTurns must be positive");
  }

  const messages = [{ role: "user", content: prompt }];

  for (let turn = 0; turn < maxTurns; turn += 1) {
    const resp = await client.chat.completions.create({
      model,
      messages,
      tools,
    });
    const msg = resp.choices?.[0]?.message;
    if (!msg) {
      return "";
    }

    const toolCalls = msg.tool_calls ?? [];
    if (toolCalls.length === 0) {
      return msg.content ?? "";
    }

    messages.push({
      role: "assistant",
      content: msg.content ?? null,
      tool_calls: toolCalls,
    });

    for (const tc of toolCalls) {
      const name = tc.function?.name;
      if (!name || !Object.hasOwn(toolHandlers, name)) {
        throw new Error(`Unknown tool requested: ${String(name)}`);
      }
      let args;
      try {
        args = JSON.parse(tc.function.arguments);
      } catch {
        throw new Error(`Invalid JSON arguments for tool: ${name}`);
      }
      if (!args || typeof args !== "object" || Array.isArray(args)) {
        throw new Error(`Tool arguments must be a JSON object for tool: ${name}`);
      }

      const result = await toolHandlers[name](args);
      messages.push({
        role: "tool",
        tool_call_id: tc.id,
        content: JSON.stringify(result),
      });
    }
  }

  throw new Error(`Max tool turns (${maxTurns}) exceeded without a final answer`);
}

const isMain =
  process.argv[1] &&
  import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href;

if (isMain) {
  const client = await createClient();
  const answer = await runToolLoop({
    client,
    model: getModel(),
    prompt: "What is the weather in Tehran right now?",
    toolHandlers: { get_weather: getWeatherDemo },
  });
  console.log(answer);
}
