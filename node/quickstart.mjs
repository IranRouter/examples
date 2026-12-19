// npm install (inside node/)
// export IRANROUTER_API_KEY="ir-..."
import path from "node:path";
import { pathToFileURL } from "node:url";

export const DEFAULT_BASE_URL = "https://iranrouter.com/v1";
export const DEFAULT_MODEL = "deepseek/deepseek-v4-flash:free"; // on a pay-as-you-go key, drop ":free"
export const DEFAULT_TIMEOUT_MS = 30_000;

function isLoopbackHost(hostname) {
  const normalized = hostname.toLowerCase();
  return (
    normalized === "localhost" ||
    normalized === "127.0.0.1" ||
    normalized === "[::1]" ||
    normalized === "::1"
  );
}

export function getApiKey(env = process.env) {
  const apiKey = (env.IRANROUTER_API_KEY ?? "").trim();
  if (!apiKey) {
    throw new Error("IRANROUTER_API_KEY is required");
  }
  return apiKey;
}

export function getBaseUrl(env = process.env) {
  const raw = (env.IRANROUTER_BASE_URL ?? DEFAULT_BASE_URL).trim() || DEFAULT_BASE_URL;
  let parsed;
  try {
    parsed = new URL(raw);
  } catch {
    throw new Error("Invalid IRANROUTER_BASE_URL");
  }
  if (parsed.username || parsed.password) {
    throw new Error("Invalid IRANROUTER_BASE_URL: embedded credentials are not allowed");
  }
  const protocol = parsed.protocol.toLowerCase();
  if (protocol === "http:" && !isLoopbackHost(parsed.hostname)) {
    throw new Error("IRANROUTER_BASE_URL must use HTTPS (HTTP is only allowed for loopback hosts)");
  }
  if (protocol !== "https:" && protocol !== "http:") {
    throw new Error("IRANROUTER_BASE_URL must use HTTPS (HTTP is only allowed for loopback hosts)");
  }
  const cleanPath = parsed.pathname.replace(/\/+$/, "");
  return `${protocol}//${parsed.host}${cleanPath}`;
}

export function getModel(env = process.env) {
  return (env.IRANROUTER_MODEL ?? DEFAULT_MODEL).trim() || DEFAULT_MODEL;
}

export async function createClient(env = process.env) {
  const { default: OpenAI } = await import("openai");
  return new OpenAI({
    apiKey: getApiKey(env),
    baseURL: getBaseUrl(env), // instead of api.openai.com
    timeout: DEFAULT_TIMEOUT_MS,
  });
}

export async function runQuickstart({
  client,
  model = DEFAULT_MODEL,
  prompt = "Hello! Introduce yourself.",
}) {
  const resp = await client.chat.completions.create({
    model,
    messages: [{ role: "user", content: prompt }],
  });
  return resp.choices?.[0]?.message?.content ?? "";
}

const isMain =
  process.argv[1] &&
  import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href;

if (isMain) {
  const client = await createClient();
  const reply = await runQuickstart({ client, model: getModel() });
  console.log(reply);
}
