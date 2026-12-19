import test from "node:test";
import assert from "node:assert/strict";

import { getApiKey, getBaseUrl, runQuickstart } from "../quickstart.mjs";
import { runStream } from "../stream.mjs";
import { fetchModelIds } from "../list_models.mjs";
import { runToolLoop } from "../function_calling.mjs";

test("getApiKey rejects missing and whitespace-only values", () => {
  assert.throws(() => getApiKey({}), /IRANROUTER_API_KEY/);
  assert.throws(() => getApiKey({ IRANROUTER_API_KEY: "   " }), /IRANROUTER_API_KEY/);
  assert.equal(getApiKey({ IRANROUTER_API_KEY: " ir-test-123 " }), "ir-test-123");
});

test("getBaseUrl enforces HTTPS except loopback and rejects credentials", () => {
  assert.equal(getBaseUrl({}), "https://iranrouter.com/v1");
  assert.equal(
    getBaseUrl({ IRANROUTER_BASE_URL: "https://iranrouter.com/v1///" }),
    "https://iranrouter.com/v1",
  );
  assert.equal(
    getBaseUrl({ IRANROUTER_BASE_URL: "http://127.0.0.1:8080/v1" }),
    "http://127.0.0.1:8080/v1",
  );
  assert.equal(
    getBaseUrl({ IRANROUTER_BASE_URL: "http://localhost:8080/v1" }),
    "http://localhost:8080/v1",
  );
  assert.equal(
    getBaseUrl({ IRANROUTER_BASE_URL: "http://[::1]:8080/v1" }),
    "http://[::1]:8080/v1",
  );
  assert.throws(
    () => getBaseUrl({ IRANROUTER_BASE_URL: "http://example.com/v1" }),
    /HTTPS/,
  );
  assert.throws(
    () => getBaseUrl({ IRANROUTER_BASE_URL: "https://user:pass@iranrouter.com/v1" }),
    /credentials/,
  );
  assert.throws(
    () => getBaseUrl({ IRANROUTER_BASE_URL: "ftp://iranrouter.com/v1" }),
    /HTTPS/,
  );
});

test("runQuickstart returns assistant content and handles empty choices", async () => {
  const calls = [];
  const fakeClient = {
    chat: {
      completions: {
        async create(req) {
          calls.push(req);
          return { choices: [{ message: { content: "Hello from Node mock!" } }] };
        },
      },
    },
  };

  const reply = await runQuickstart({
    client: fakeClient,
    model: "deepseek/deepseek-v4-flash:free",
  });
  assert.equal(reply, "Hello from Node mock!");
  assert.equal(calls[0].model, "deepseek/deepseek-v4-flash:free");

  const emptyClient = {
    chat: { completions: { async create() { return { choices: [] }; } } },
  };
  assert.equal(await runQuickstart({ client: emptyClient, model: "m" }), "");
});

test("runStream collects delta text and final usage chunk", async () => {
  let capturedReq;
  const fakeClient = {
    chat: {
      completions: {
        async create(req) {
          capturedReq = req;
          async function* gen() {
            yield { choices: [{ delta: { content: "Salam " } }] };
            yield { choices: [{ delta: { content: null } }] };
            yield { choices: [{ delta: { content: "Iran" } }] };
            yield { choices: [], usage: { prompt_tokens: 4, completion_tokens: 2, total_tokens: 6 } };
          }
          return gen();
        },
      },
    },
  };

  const parts = [];
  const usage = await runStream({
    client: fakeClient,
    model: "m",
    prompt: "Hi",
    onDelta: (chunk) => parts.push(chunk),
  });

  assert.equal(capturedReq.stream, true);
  assert.deepEqual(capturedReq.stream_options, { include_usage: true });
  assert.equal(parts.join(""), "Salam Iran");
  assert.equal(usage.total_tokens, 6);
});

test("fetchModelIds returns sorted unique IDs", async () => {
  const fakeClient = {
    models: {
      async list() {
        return {
          async *[Symbol.asyncIterator]() {
            yield { id: "z/model" };
            yield { id: "a/model" };
            yield { id: "a/model" };
          },
        };
      },
    },
  };

  const ids = await fetchModelIds({ client: fakeClient });
  assert.deepEqual(ids, ["a/model", "z/model"]);
});

test("runToolLoop handles tool calls, unknown tools, bad JSON, and maxTurns", async () => {
  let turn = 0;
  const fakeClient = {
    chat: {
      completions: {
        async create(req) {
          turn += 1;
          if (turn === 1) {
            return {
              choices: [
                {
                  message: {
                    role: "assistant",
                    content: null,
                    tool_calls: [
                      {
                        id: "call_1",
                        type: "function",
                        function: { name: "get_weather", arguments: '{"city":"Tehran"}' },
                      },
                    ],
                  },
                },
              ],
            };
          }
          assert.equal(req.messages.at(-1).role, "tool");
          assert.equal(req.messages.at(-1).tool_call_id, "call_1");
          return {
            choices: [{ message: { role: "assistant", content: "Tehran is clear." } }],
          };
        },
      },
    },
  };

  const answer = await runToolLoop({
    client: fakeClient,
    model: "m",
    prompt: "Weather?",
    toolHandlers: {
      get_weather: ({ city }) => ({ city, temp_c: 21 }),
    },
    maxTurns: 3,
  });
  assert.equal(answer, "Tehran is clear.");

  const unknownToolClient = {
    chat: {
      completions: {
        async create() {
          return {
            choices: [
              {
                message: {
                  role: "assistant",
                  tool_calls: [{ id: "c", type: "function", function: { name: "bad", arguments: "{}" } }],
                },
              },
            ],
          };
        },
      },
    },
  };
  await assert.rejects(
    () => runToolLoop({ client: unknownToolClient, model: "m", prompt: "x", toolHandlers: {} }),
    /Unknown tool/,
  );

  const badJsonClient = {
    chat: {
      completions: {
        async create() {
          return {
            choices: [
              {
                message: {
                  role: "assistant",
                  tool_calls: [{ id: "c", type: "function", function: { name: "get_weather", arguments: "{oops" } }],
                },
              },
            ],
          };
        },
      },
    },
  };
  await assert.rejects(
    () =>
      runToolLoop({
        client: badJsonClient,
        model: "m",
        prompt: "x",
        toolHandlers: { get_weather: () => ({}) },
      }),
    /Invalid JSON/,
  );

  const loopingClient = {
    chat: {
      completions: {
        async create() {
          return {
            choices: [
              {
                message: {
                  role: "assistant",
                  tool_calls: [{ id: "c", type: "function", function: { name: "get_weather", arguments: '{"city":"Tabriz"}' } }],
                },
              },
            ],
          };
        },
      },
    },
  };
  await assert.rejects(
    () =>
      runToolLoop({
        client: loopingClient,
        model: "m",
        prompt: "x",
        toolHandlers: { get_weather: () => ({ ok: true }) },
        maxTurns: 2,
      }),
    /Max tool turns/,
  );
});
