# pip install openai
# export IRANROUTER_API_KEY="ir-..."
import os

from openai import OpenAI

client = OpenAI(
    api_key=os.environ["IRANROUTER_API_KEY"],
    base_url="https://iranrouter.com/v1",  # instead of api.openai.com
)

resp = client.chat.completions.create(
    model="deepseek/deepseek-v4-flash:free",  # free plan; on a pay-as-you-go key drop ":free"
    messages=[{"role": "user", "content": "Hello! Introduce yourself."}],
)
print(resp.choices[0].message.content)
