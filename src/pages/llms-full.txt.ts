// llms-full.txt: every page of the site as Markdown, in the order of the
// sidebar, in one file. See src/lib/twins.ts.
import type { APIRoute } from "astro";
import { pages, twin } from "../lib/twins";

export const GET: APIRoute = async ({ site }) => {
  const base = site ?? new URL("https://dbimp.xoxo.sh");
  const all = await pages();
  const text = all.map((p) => twin(p, base)).join("\n---\n\n");
  return new Response(text, { headers: { "Content-Type": "text/plain; charset=utf-8" } });
};
