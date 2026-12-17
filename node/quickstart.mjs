// npm install openai
// export IRANROUTER_API_KEY="ir-..."
import OpenAI from "openai";

const client = new OpenAI({
  apiKey: process.env.IRANROUTER_API_KEY,
  baseURL: "https://iranrouter.com/v1", // instead of api.openai.com
});

const resp = await client.chat.completions.create({
  model: "deepseek/deepseek-v4-flash:free", // free plan; on a pay-as-you-go key drop ":free"
  messages: [{ role: "user", content: "Hello! Introduce yourself." }],
});
console.log(resp.choices[0].message.content);
