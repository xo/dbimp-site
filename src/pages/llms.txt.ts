// llms.txt: the index of the site for agents, with a link to the Markdown
// twin of each page. See https://llmstxt.org and src/lib/twins.ts.
import type { APIRoute } from "astro";
import { groups, inGroup, pages, twinPath } from "../lib/twins";

export const GET: APIRoute = async ({ site }) => {
  const base = site ?? new URL("https://dbimp.xoxo.sh");
  const all = await pages();
  const lines = [
    "# dbimp",
    "",
    "> dbimp is a Go module of database/sql drivers for databases that have no idiomatic Go driver and take queries over HTTP. The drivers use the standard library, need no cgo, and are the drivers of usql and dbtpl. Four sister drivers, for Oracle, Cassandra, ODBC and SQLite, are separate modules of the same family. This site shows each driver with its DSN, types and features, and with recordings of real runs.",
    "",
    "Each link below is the Markdown of a page. A driver page holds the import line, the DSN, a working program, the type table, the features and the commands that start a test server with dbrun. The API reference is at https://pkg.go.dev/github.com/xo/dbimp. /llms-full.txt holds every page in one file.",
    "",
    `- [Home](${new URL("/index.md", base)}): ${all[0]?.data.description ?? ""}`,
  ];
  for (const [label, dir] of groups) {
    const members = all.filter((p) => inGroup(p, dir));
    if (members.length === 0) continue;
    lines.push("", `## ${label}`, "");
    for (const p of members) {
      const desc = p.data.description ? `: ${p.data.description}` : "";
      lines.push(`- [${p.data.title}](${new URL(twinPath(p), base)})${desc}`);
    }
  }
  return new Response(lines.join("\n") + "\n", {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
};
