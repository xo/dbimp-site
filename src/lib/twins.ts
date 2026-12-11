// The text of the Markdown twins of the pages, of llms.txt and of
// llms-full.txt, for agents. A twin is the Markdown file of a page, with each
// directive replaced by Markdown (src/lib/expand.mjs). The pages and the
// twins come from the same files, so they hold the same facts. See D9.
import { getCollection, type CollectionEntry } from "astro:content";
import { expand } from "./expand.mjs";

type Page = CollectionEntry<"docs">;

/** The groups of the sidebar, in its order, with their folders. */
export const groups: [string, string][] = [
  ["Get started", "start"],
  ["Concepts", "concepts"],
  ["Drivers", "drivers"],
  ["Sister drivers", "sisters"],
  ["Showcase", "showcase"],
  ["Project", "project"],
];

/** first is 1 for the index page of a folder, which comes first in its group. */
const first = (p: Page) => (groups.some(([, dir]) => p.id === dir) ? 1 : 0);

/** inGroup tells whether a page is in the folder dir, with its index page. */
export const inGroup = (p: Page, dir: string) => p.id === dir || p.id.startsWith(dir + "/");

/** pages returns the pages of the site, in the order of the sidebar. */
export async function pages(): Promise<Page[]> {
  const all = await getCollection("docs");
  const order = (p: Page) => p.data.sidebar?.order ?? 1000;
  const out: Page[] = all.filter((p) => p.id === "index");
  for (const [, dir] of groups) {
    out.push(
      ...all
        .filter((p) => inGroup(p, dir))
        .sort((a, b) => order(a) - order(b) || first(b) - first(a) || a.id.localeCompare(b.id))
    );
  }
  return out;
}

/** twinPath returns the address of the twin of a page, such as /start/install.md. */
export function twinPath(p: Page): string {
  return `/${slug(p)}.md`;
}

/** slug returns the id of a page without a final /index, with "index" for the home page. */
function slug(p: Page): string {
  return p.id === "index" ? "index" : p.id.replace(/\/index$/, "");
}

/** pagePath returns the address of a page, such as /start/install/. */
export function pagePath(p: Page): string {
  return p.id === "index" ? "/" : `/${slug(p)}/`;
}

/** twin returns the Markdown twin of a page. */
export function twin(p: Page, site: URL): string {
  const head = [`# ${p.data.title}`, ""];
  if (p.data.description) head.push(`> ${p.data.description}`, "");
  head.push(`The page: ${new URL(pagePath(p), site)}`, "", "");
  return head.join("\n") + expand(p.body ?? "", `src/content/docs/${p.id}.md`).trim() + "\n";
}
