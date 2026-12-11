// Tells the search engines that take IndexNow about changed pages. It is not
// part of the build, and it is optional (D14). It sends only addresses on the
// host of the site, and no other data.
//
//   node scripts/indexnow.mjs /concepts/dsn/ /drivers/clickhouse/
//   node scripts/indexnow.mjs --all
//
// The first run makes a random key and writes it to public/<key>.txt, as the
// protocol needs. Build and publish the site, so that the file is on the host,
// and then run the script again. It sends the key to api.indexnow.org, which
// shares it with the engines that take part.

import { existsSync } from "node:fs";
import { readdir, readFile, writeFile } from "node:fs/promises";
import { randomBytes } from "node:crypto";

const root = new URL("..", import.meta.url).pathname;
const site = new URL(process.env.SITE_URL ?? "https://dbimp.xoxo.sh");

// The key is the name of the one file of public/ that is 32 hexadecimal
// characters with .txt.
const existing = (await readdir(`${root}public`)).find((f) => /^[0-9a-f]{32}\.txt$/.test(f));
const key = existing ? existing.slice(0, -4) : randomBytes(16).toString("hex");
if (!existing) {
  await writeFile(`${root}public/${key}.txt`, key + "\n");
  console.log(`wrote public/${key}.txt. Build and publish the site, then run this script again.`);
  process.exit(0);
}
if ((await readFile(`${root}public/${key}.txt`, "utf8")).trim() !== key) {
  console.error(`public/${key}.txt must hold the key ${key}`);
  process.exit(1);
}

let paths = process.argv.slice(2);
if (paths[0] === "--all") {
  const sitemap = await readFile(`${root}dist/sitemap-0.xml`, "utf8").catch(() => "");
  paths = [...sitemap.matchAll(/<loc>([^<]+)<\/loc>/g)].map((m) => new URL(m[1]).pathname);
}
if (paths.length === 0 || paths.some((p) => !p.startsWith("/"))) {
  console.error("usage: node scripts/indexnow.mjs --all | /path/ ...");
  process.exit(2);
}

const res = await fetch("https://api.indexnow.org/indexnow", {
  method: "POST",
  headers: { "Content-Type": "application/json; charset=utf-8" },
  body: JSON.stringify({
    host: site.host,
    key,
    keyLocation: new URL(`/${key}.txt`, site).href,
    urlList: paths.map((p) => new URL(p, site).href),
  }),
});
console.log(`IndexNow answered ${res.status} for ${paths.length} addresses`);
if (!res.ok && existsSync(`${root}public/${key}.txt`)) process.exitCode = 1;
