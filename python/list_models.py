# Lists exactly the models your key can call (on the free plan, pick from this list).
import os

from openai import OpenAI

client = OpenAI(
    api_key=os.environ["IRANROUTER_API_KEY"],
    base_url="https://iranrouter.com/v1",
)

for m in client.models.list():
    print(m.id)
