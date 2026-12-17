# pip install openai
# export IRANROUTER_API_KEY="ir-..."
import os

from openai import OpenAI

client = OpenAI(
    api_key=os.environ["IRANROUTER_API_KEY"],
    base_url="https://iranrouter.com/v1",
)

stream = client.chat.completions.create(
    model="deepseek/deepseek-v4-flash:free",  # free plan; on a pay-as-you-go key drop ":free"
    messages=[{"role": "user", "content": "Write a short story"}],
    stream=True,
    stream_options={"include_usage": True},  # the last chunk carries token counts and cost
)
for chunk in stream:
    if chunk.choices:
        print(chunk.choices[0].delta.content or "", end="", flush=True)
print()
