// Lists exactly the models your key can call (on the free plan, pick from this list).
// npm install (inside node/)
// export IRANROUTER_API_KEY="ir-..."
import path from "node:path";
import { pathToFileURL } from "node:url";
import { createClient } from "./quickstart.mjs";

export async function fetchModelIds({ client }) {
  const ids = new Set();
  const list = await client.models.list();
  for await (const model of list) {
    if (model?.id) {
      ids.add(model.id);
    }
  }
  return [...ids].sort();
}

const isMain =
  process.argv[1] &&
  import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href;

if (isMain) {
  const client = await createClient();
  const ids = await fetchModelIds({ client });
  for (const id of ids) {
    console.log(id);
  }
}
