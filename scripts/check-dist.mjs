// Checks the built site in dist/ (D6, D14):
//
//   - no page, style or SVG loads something from another host. A link that a
//     reader follows is not a load, and is not checked. dist/admin/ is not
//     checked.
//   - every page has one canonical link on the host of the site, one title and
//     one description, and no other page has the same title or description.
//   - every JSON-LD block parses.
//   - every page has a Markdown twin, and every link of llms.txt resolves.
//   - robots.txt and the sitemap agree: robots.txt names a sitemap that exists.
//   - every page that has a recording loads the player script, and no page
//     without one names ghostty-web.
//
//   node scripts/check-dist.mjs

import { existsSync } from "node:fs";
import { readdir, readFile } from "node:fs/promises";
import { join, relative } from "node:path";

const root = new URL("..", import.meta.url).pathname;
const dist = join(root, "dist");
const siteURL = new URL(process.env.SITE_URL ?? "https://dbimp.xoxo.sh");
const own = siteURL.host;

async function* walk(dir) {
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) {
      if (path === join(dist, "admin")) continue;
      yield* walk(path);
    } else {
      yield path;
    }
  }
}

function foreign(url) {
  if (!/^(https?:)?\/\//.test(url)) return false;
  return new URL(url, "https://" + own).host !== own;
}

// The tags and attributes that load what they name. A <link> loads only for
// some values of rel.
const loads =
  /<(script|img|iframe|source|video|audio|embed|object)\b[^>]*?\s(?:src|data|poster)="([^"]+)"/gi;
const links = /<link\b([^>]*)>/gi;
const loadingRel =
  /\brel="[^"]*\b(stylesheet|preload|modulepreload|prefetch|icon|manifest|apple-touch-icon)\b/i;
const cssURL = /url\(\s*["']?([^"')]+)["']?\s*\)|@import\s+["']([^"']+)["']/gi;
// The attributes of SVG that load what they name. xmlns names a namespace and
// loads nothing.
const svgLoads = /\s(?:href|xlink:href|src)="([^"]+)"/gi;

const problems = [];
const titles = new Map();
const descriptions = new Map();
const pages = [];

for await (const path of walk(dist)) {
  const name = relative(root, path);
  if (path.endsWith(".html")) {
    const html = await readFile(path, "utf8");
    for (const [, tag, url] of html.matchAll(loads)) {
      if (foreign(url)) problems.push(`${name}: <${tag}> loads ${url}`);
    }
    for (const [, attrs] of html.matchAll(links)) {
      const href = attrs.match(/\bhref="([^"]+)"/)?.[1];
      if (href && loadingRel.test(attrs) && foreign(href)) {
        problems.push(`${name}: <link> loads ${href}`);
      }
    }
    // 404.html is the page for a missing address. It has no canonical link.
    if (name === "dist/404.html") continue;
    pages.push(path);
    const canon = [...html.matchAll(/<link\b[^>]*\brel="canonical"[^>]*>/gi)];
    if (canon.length !== 1) {
      problems.push(`${name}: ${canon.length} canonical links, want 1`);
    } else {
      const href = canon[0][0].match(/\bhref="([^"]+)"/)?.[1] ?? "";
      if (!href.endsWith("/") || new URL(href).host !== own) {
        problems.push(`${name}: canonical ${href} is not a path with a slash on ${own}`);
      }
    }
    const title = html.match(/<title>([^<]*)<\/title>/)?.[1];
    const desc = html.match(/<meta name="description" content="([^"]*)"/)?.[1];
    if (!title) problems.push(`${name}: no title`);
    if (!desc) problems.push(`${name}: no description`);
    if (title) {
      if (titles.has(title)) problems.push(`${name}: same title as ${titles.get(title)}`);
      titles.set(title, name);
    }
    if (desc) {
      if (descriptions.has(desc))
        problems.push(`${name}: same description as ${descriptions.get(desc)}`);
      descriptions.set(desc, name);
    }
    if (/<meta name="keywords"/i.test(html)) problems.push(`${name}: has meta keywords`);
    for (const [, json] of html.matchAll(
      /<script type="application\/ld\+json">([\s\S]*?)<\/script>/g
    )) {
      try {
        JSON.parse(json);
      } catch (err) {
        problems.push(`${name}: JSON-LD does not parse: ${err.message}`);
      }
    }
    // The Markdown twin sits at the address of the page, with .md.
    const dir = relative(dist, path).replace(/(^|\/)index\.html$/, "");
    const twin = join(dist, dir === "" ? "index.md" : dir + ".md");
    if (!existsSync(twin)) {
      problems.push(`${name}: no Markdown twin ${relative(root, twin)}`);
    } else if (
      !(await readFile(twin, "utf8")).includes(
        siteURL.origin + (dir === "" ? "/" : "/" + dir + "/")
      )
    ) {
      problems.push(`${relative(root, twin)}: does not name the canonical address of the page`);
    }
    // The script that plays a recording is part of the head of every page. It
    // loads ghostty-web only when the page has a recording (D8), so a page with
    // no recording must not name ghostty-web.
    const figure = html.includes('class="dbimp-cast"');
    if (figure && !/\/_astro\/Head\.astro[^"]*\.js/.test(html)) {
      problems.push(`${name}: has a recording and loads no player`);
    }
    if (!figure && html.includes("ghostty-web")) {
      problems.push(`${name}: names ghostty-web and has no recording`);
    }
  } else if (path.endsWith(".svg")) {
    const svg = await readFile(path, "utf8");
    for (const [, url] of svg.matchAll(svgLoads)) {
      if (foreign(url)) problems.push(`${name}: loads ${url}`);
    }
    for (const [, a, b] of svg.matchAll(cssURL)) {
      const url = a ?? b;
      if (foreign(url)) problems.push(`${name}: loads ${url}`);
    }
  } else if (path.endsWith(".css")) {
    const css = await readFile(path, "utf8");
    for (const [, a, b] of css.matchAll(cssURL)) {
      const url = a ?? b;
      if (foreign(url)) problems.push(`${name}: loads ${url}`);
    }
  }
}

// robots.txt and the sitemap.
const robots = await readFile(join(dist, "robots.txt"), "utf8").catch(() => "");
const sitemaps = [...robots.matchAll(/^Sitemap:\s*(\S+)/gim)].map((m) => m[1]);
if (sitemaps.length === 0) problems.push("robots.txt names no sitemap");
for (const s of sitemaps) {
  const u = new URL(s);
  if (u.host !== own) problems.push(`robots.txt: sitemap ${s} is not on ${own}`);
  if (!existsSync(join(dist, u.pathname)))
    problems.push(`robots.txt: sitemap ${s} is not in dist/`);
}
for (const bot of ["Googlebot", "Bingbot", "OAI-SearchBot", "Claude-SearchBot", "PerplexityBot"]) {
  if (!new RegExp(`User-agent: ${bot}\\nAllow: /`).test(robots))
    problems.push(`robots.txt: ${bot} is not allowed`);
}
if (/User-agent: (GPTBot|ClaudeBot|CCBot|Google-Extended)\nDisallow/.test(robots)) {
  problems.push("robots.txt blocks a crawler that trains models, which D14 does not do");
}
const sitemapText = await readFile(join(dist, "sitemap-0.xml"), "utf8").catch(() => "");
if (sitemapText === "") problems.push("dist/sitemap-0.xml is missing");
for (const p of pages) {
  const dir = relative(dist, p).replace(/(^|\/)index\.html$/, "");
  const loc = siteURL.origin + (dir === "" ? "/" : "/" + dir + "/");
  if (sitemapText !== "" && !sitemapText.includes(`<loc>${loc}</loc>`)) {
    problems.push(`sitemap-0.xml does not list ${loc}`);
  }
}

// llms.txt: each link resolves to a file of dist/.
const llms = await readFile(join(dist, "llms.txt"), "utf8").catch(() => "");
if (llms === "") problems.push("dist/llms.txt is missing");
for (const [, href] of llms.matchAll(/\]\((https?:[^)]+)\)/g)) {
  const u = new URL(href);
  if (u.host !== own) {
    problems.push(`llms.txt: ${href} is not on ${own}`);
  } else if (!existsSync(join(dist, u.pathname))) {
    problems.push(`llms.txt: ${href} is not in dist/`);
  }
}
if (!existsSync(join(dist, "llms-full.txt"))) problems.push("dist/llms-full.txt is missing");
if (!existsSync(join(dist, "404.html"))) problems.push("dist/404.html is missing");
if (!existsSync(join(dist, "og.png"))) problems.push("dist/og.png is missing");

if (problems.length > 0) {
  console.error("the built site has problems:\n" + problems.join("\n"));
  process.exit(1);
}
console.log(
  `${pages.length} pages checked: nothing loads from another host than ${own}, and the lints pass`
);
