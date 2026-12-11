// robots.txt. It lets every crawler in, names the sitemap, and names the
// search crawlers of the main engines and assistants, so that a reader of the
// file sees that they are welcome. dbimp is open source, so it does not block
// the crawlers that train models (D14). The sitemap is the one that Starlight
// writes, sitemap-index.xml, and scripts/check-dist.mjs checks that it
// exists.
import type { APIRoute } from "astro";

const crawlers = ["Googlebot", "Bingbot", "OAI-SearchBot", "Claude-SearchBot", "PerplexityBot"];

export const GET: APIRoute = ({ site }) => {
  const base = site ?? new URL("https://dbimp.xoxo.sh");
  const lines = ["User-agent: *", "Allow: /", "Disallow: /admin/", ""];
  for (const c of crawlers) lines.push(`User-agent: ${c}`, "Allow: /", "");
  lines.push(`Sitemap: ${new URL("/sitemap-index.xml", base)}`);
  return new Response(lines.join("\n") + "\n", {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
};
