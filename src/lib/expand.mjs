// The text of the directives of the pages, as Markdown. A page is Markdown
// with these leaf directives, each on a line of its own (D4):
//
//   ::cast[Caption]{name="first-program"}
//   ::program{name="first-program"}
//   ::driver{name="clickhouse" part="start"}
//   ::drivers
//   ::kinds
//   ::releases{limit="10"}
//
// expand replaces each directive with its Markdown. The Markdown twins of the
// pages and llms-full.txt use it (src/lib/twins.ts), and so does the build,
// which colors the code blocks of the result (src/lib/highlight.mjs). So the
// site and the twins hold the same facts. The Satteri plugin that shows the
// directives on the pages is src/lib/directives.mjs. A wrong directive stops
// the build. See docs/CONTENT.md.

import { existsSync, readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { pathToFileURL } from "node:url";

// The root of the repository. The build and the tests run there. Vite bundles
// the files of src/pages/, so a path relative to the file does not work.
const root = pathToFileURL(process.cwd() + "/");

/** The address of the repository of this site on GitHub. */
export const repoURL = "https://github.com/xo/dbimp-site";

/** The address of the repository of dbimp on GitHub. */
export const dbimpURL = "https://github.com/xo/dbimp";

const nameRE = /^[a-z0-9][a-z0-9-]*(\/[a-z0-9][a-z0-9-]*)*$/;

/** escape returns s with the characters that HTML reads replaced. */
export function escape(s) {
  return String(s)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

/** checkName throws when name is not the name of a recording, a tutorial or a driver. */
function checkName(directive, name, where) {
  if (!nameRE.test(name ?? "")) {
    throw new Error(`${where}: ::${directive} needs name="<name>", with a-z, 0-9 and -`);
  }
}

// The data of the drivers, which `go run ./cmd/gen` writes from dbimp.
let driverData;

/** driverData reads src/data/generated/drivers.json. */
export function data(where = "a page") {
  if (driverData === undefined) {
    const file = new URL("src/data/generated/drivers.json", root);
    if (!existsSync(file)) {
      throw new Error(
        `${where}: src/data/generated/drivers.json does not exist. Run go run ./cmd/gen`
      );
    }
    driverData = JSON.parse(readFileSync(file, "utf8"));
  }
  return driverData;
}

let dbrunData;

/** dbrun reads src/data/generated/dbrun.json, which `go run ./cmd/gen -dbmeta DIR` writes. */
export function dbrun(where = "a page") {
  if (dbrunData === undefined) {
    const file = new URL("src/data/generated/dbrun.json", root);
    if (!existsSync(file)) {
      throw new Error(
        `${where}: src/data/generated/dbrun.json does not exist. Run go run ./cmd/gen -dbmeta <dbmeta>`
      );
    }
    dbrunData = JSON.parse(readFileSync(file, "utf8"));
  }
  return dbrunData;
}

/** driver returns the data of one driver. */
export function driver(name, where = "a page") {
  checkName("driver", name, where);
  const d = data(where).drivers.find((d) => d.name === name);
  if (d === undefined) {
    throw new Error(`${where}: dbimp ${data(where).version} has no driver ${name}`);
  }
  return d;
}

/** importPath returns the import path of the package of a driver. */
export function importPath(d) {
  return d.sister ? d.module : `${d.module ?? data().module}/${d.name}`;
}

/** pkgURL returns the page of a driver on pkg.go.dev. */
export function pkgURL(name) {
  const d = driver(name);
  return `https://pkg.go.dev/${importPath(d)}`;
}

/** docURL returns the document of dbimp about a driver, at the pinned version. */
export function docURL(name) {
  return `${dbimpURL}/blob/${data().version}/docs/${name.toUpperCase()}.md`;
}

/** The pinned release of the module that holds a driver. */
function moduleVersion(d) {
  return d.sister ? d.moduleVersion : data().version;
}

/** cell returns text for a cell of a Markdown table. */
function cell(text) {
  return String(text).replaceAll("|", "\\|").replaceAll("\n", " ");
}

/** prose returns text for a cell, with no "<" outside code that starts a tag. */
function prose(text) {
  return cell(text).replace(/(`[^`]*`)|</g, (_, span) => span ?? "\\<");
}

/** oldestText names the oldest release of the server that the driver was tested on. */
export function oldestText(d) {
  if (!d.oldestTested || d.oldestTested.startsWith("none.")) return "";
  return `Oldest release tested: ${d.oldestTested}`;
}

/** portText says which port a DSN with no port has. */
export function portText(d) {
  if (d.defaultPort?.startsWith("None. ")) return d.defaultPort.slice(6) + ".";
  if (d.defaultPort) return `If the DSN names no port, the driver uses ${d.defaultPort}.`;
  return d.port ? `The form names the port ${d.port}.` : "";
}

/** code returns text as inline code that a table cell can hold. */
function code(text) {
  const t = cell(text);
  return t === "" ? "" : "`" + t.replaceAll("`", "") + "`";
}

/** table returns a Markdown table. */
function table(head, rows) {
  return [
    `| ${head.join(" | ")} |`,
    `| ${head.map(() => "---").join(" | ")} |`,
    ...rows.map((r) => `| ${r.join(" | ")} |`),
  ].join("\n");
}

/** fence returns text as a Markdown code block. */
function fence(lang, text) {
  return "````" + lang + "\n" + text.replace(/\n+$/, "") + "\n````";
}

/** startMarkdown returns the sections about installing and the DSN. */
function startMarkdown(d, where) {
  const v = moduleVersion(d);
  const path = importPath(d);
  const module = d.sister ? d.module : data(where).module;
  const out = [
    "## Install and import",
    "",
    d.sister
      ? `This driver is a sister of dbimp. It is the module \`${module}\`, which is outside the dbimp module and has its own releases. This page documents ${v}. [The dbimp family](/concepts/family/) says why.`
      : `The driver is the package \`${path}\`. The module is \`${module}\`, and this page documents ${v}. The driver needs Go 1.27 and no cgo.`,
    "",
    fence("sh", `go get ${path}@latest`),
    "",
  ];
  if (d.requirements) {
    out.push(`What the README of the driver says that it needs: ${d.requirements}`, "");
  }
  out.push(
    `Import the package for its side effect. It registers the one name \`${d.name}\` with \`database/sql\`.`,
    "",
    fence("go", `import (\n\t"database/sql"\n\n\t_ "${path}"\n)\n\n${d.open}`),
    "",
    "## The DSN",
    "",
    d.name === "sqlite3wasm" || d.name === "duckdbwasm"
      ? "The name of the database is not a URL. The README of the driver gives this form:"
      : d.name === "odbc"
        ? "The DSN is a URL with the scheme `odbc+<driver>`, or an ODBC connection string. The README of the driver gives this example:"
        : `The DSN is a URL whose scheme is \`${d.name}\`, which \`net/url\` parses. Its form is:`,
    "",
    fence("text", d.dsn),
    ""
  );
  if (portText(d)) out.push(portText(d), "");
  if (oldestText(d)) out.push(oldestText(d), "");
  if (!d.sister) {
    out.push(
      "The driver refuses a key of the query that it does not know, and a key that appears twice. Read [the DSN](/concepts/dsn/) for the rules that every driver follows.",
      ""
    );
  } else {
    out.push("Read [the DSN](/concepts/dsn/) for the rules that the family follows.", "");
  }
  return out.join("\n");
}

/** tryMarkdown returns the section that starts a test server with dbrun. */
function tryMarkdown(d, where) {
  const info = dbrun(where).drivers[d.name];
  const out = ["## Try it with dbrun", ""];
  if (d.name === "sqlite3wasm" || d.name === "duckdbwasm") {
    out.push(
      "This driver has no server. Every database is in memory, so you need no dbrun. Run the program of this page as it is.",
      ""
    );
    return out.join("\n");
  }
  const env = info?.env ?? d.name.toUpperCase() + "_DSN";
  if (!info) {
    out.push(
      `dbrun has no server for ${d.database}. It is a hosted service, so the program needs your own account. Set \`${env}\` to the DSN of your service, in the form above, and run the program. [Run a database with dbrun](/concepts/dbrun/) lists what dbrun can start.`,
      ""
    );
    return out.join("\n");
  }
  const main = info.products[0];
  out.push(
    `[dbrun](/concepts/dbrun/) starts a test server from a checkout of \`github.com/xo/dbmeta\`. It needs Podman or Docker. These commands start the newest release that dbrun holds for this driver, \`${main.release}\`, in the tier ${main.tier}:`,
    "",
    fence(
      "sh",
      [
        "git clone https://github.com/xo/dbmeta",
        "cd dbmeta/test",
        "export DBMETA_OWNER_NAME=dbimp",
        `go run ./cmd/dbrun start ${main.release}`,
        `export ${env}=$(go run ./cmd/dbrun dsn --json ${main.release} | jq -r '.[0].url')`,
      ].join("\n")
    ),
    "",
    `Then run the program of this page in the \`tutorials\` folder of [the repository of this site](${repoURL}), with the same shell:`,
    "",
    fence("sh", `cd path/to/dbimp-site/tutorials\ngo run ./drivers/${d.name}`),
    "",
    "When you are done, stop the server and remove it:",
    "",
    fence(
      "sh",
      `cd path/to/dbmeta/test\ngo run ./cmd/dbrun stop ${main.release}\ngo run ./cmd/dbrun remove ${main.release}`
    ),
    ""
  );
  if (d.name === "odbc") {
    out.push(
      "The URL that dbrun prints is a PostgreSQL URL. Replace its scheme `postgres` with `odbc+PostgreSQL+Unicode`, the name of the ODBC driver of PostgreSQL on your machine. `odbcinst -q -d` lists the names that you have.",
      ""
    );
  } else if (main.scheme !== d.name) {
    out.push(
      `The URL that dbrun prints has the scheme \`${main.scheme}\`, which is the scheme of the database. The driver reads the scheme \`${d.name}\`, so change the scheme before you use the URL.`,
      ""
    );
  }
  if (info.products.length > 1) {
    out.push(
      "dbrun holds more products that the driver can use:",
      "",
      ...info.products.map(
        (p) => `- \`${p.release}\`, the newest of ${p.product}, in the tier ${p.tier}`
      ),
      ""
    );
  }
  const releases = main.releases;
  out.push(
    `The list of releases comes from dbmeta ${dbrun(where).dbmeta}. \`go run ./cmd/dbrun list ${main.product}\` prints the releases that your checkout holds, and \`start\` takes any of them: ${releases.map((r) => "`" + r + "`").join(", ")}.`,
    ""
  );
  return out.join("\n");
}

/** referenceMarkdown returns the sections about options, types, features and links. */
function referenceMarkdown(d) {
  const out = [];
  if (d.options?.length) {
    out.push(
      "## Options",
      "",
      "An option changes one statement. Pass it as an argument of the statement, or put it in the context with `WithOptions`. See [options per statement](/concepts/options/).",
      "",
      table(
        ["Option", "What it does"],
        d.options.map((o) => [code(o.signature), prose(o.doc)])
      ),
      ""
    );
  }
  const hasKind = d.types.some((t) => t.kind);
  const hasScan = d.types.some((t) => t.scan);
  out.push(
    "## Types",
    "",
    `Each value has the Go type that fits the type that the database names for its column. ${hasKind ? "The column Kind names the family of the type, which [values and types](/concepts/values/) describes. " : ""}A NULL is \`nil\`.`,
    "",
    table(
      ["Wire type", ...(hasKind ? ["Kind"] : []), "Go type", ...(hasScan ? ["Scan type"] : [])],
      d.types.map((t) => [
        code(t.wire),
        ...(hasKind ? [cell(t.kind)] : []),
        cell(t.go),
        ...(hasScan ? [code(t.scan)] : []),
      ])
    ),
    "",
    "## Features and limits",
    ""
  );
  if (d.transactions === true) {
    out.push("The driver starts transactions with `BeginTx`.", "");
  } else if (d.transactions === false) {
    out.push(
      "The driver does not start transactions. `BeginTx` fails with `dbimp.ErrNotSupported`.",
      ""
    );
  }
  if (d.features?.length) {
    out.push(...d.features.map((f) => `- ${f}`), "");
  }
  if (d.interfaces?.length) {
    out.push(
      "The table lists the interfaces of `database/sql/driver` and says whether the driver implements each one, and why.",
      "",
      table(
        ["Interface", "Implemented", "Why"],
        d.interfaces.map((i) => [code(i.name), i.implemented ? "yes" : "no", cell(i.reason)])
      ),
      ""
    );
  }
  out.push("## More", "", `- [Package documentation on pkg.go.dev](${pkgURL(d.name)})`);
  if (d.sister) {
    for (const s of d.sources ?? [])
      out.push(`- [${s.label} of the module at ${d.moduleVersion}](${s.url})`);
  } else {
    out.push(
      `- [What dbimp knows about the server](${docURL(d.name)}), measured for the driver`,
      `- [The release ${d.first}](${dbimpURL}/releases/tag/${d.first}), which first held the driver`
    );
  }
  out.push("");
  return out.join("\n");
}

/** driverMarkdown returns the facts of a driver. part is "start", "try", "reference" or "" for all. */
export function driverMarkdown(name, part, where) {
  const d = driver(name, where);
  const parts = {
    start: () => startMarkdown(d, where),
    try: () => tryMarkdown(d, where),
    reference: () => referenceMarkdown(d),
  };
  if (part !== "" && !(part in parts)) {
    throw new Error(`${where}: ::driver part must be start, try or reference, not ${part}`);
  }
  return (part === "" ? Object.values(parts).map((f) => f()) : [parts[part]()]).join("\n").trim();
}

/** inGroup returns the drivers of a group: "dbimp", "sister", or all for "". */
function inGroup(where, group) {
  if (!["", "dbimp", "sister"].includes(group)) {
    throw new Error(`${where}: ::drivers group must be dbimp or sister, not ${group}`);
  }
  return data(where).drivers.filter((d) => group === "" || !!d.sister === (group === "sister"));
}

/** driversMarkdown returns the list of the drivers as Markdown. */
export function driversMarkdown(where, group = "") {
  return inGroup(where, group)
    .map((d) => `- [${d.name}](/${d.sister ? "sisters" : "drivers"}/${d.name}/): ${d.database}`)
    .join("\n");
}

/** driversHTML returns the grid of the drivers. */
export function driversHTML(where, group = "") {
  const items = inGroup(where, group)
    .map(
      (d) =>
        `<li><a href="/${d.sister ? "sisters" : "drivers"}/${d.name}/"><strong>${escape(d.name)}</strong><span>${escape(d.database)}</span></a></li>`
    )
    .join("");
  return `<ul class="dbimp-drivers">${items}</ul>`;
}

/** kindsMarkdown returns the table of the kinds of type. */
export function kindsMarkdown(where) {
  return table(
    ["Kind", "What it is", "Go type"],
    data(where).kinds.map((k) => [cell(k.name), cell(k.what), cell(k.go)])
  );
}

/** The two files of a recording, which cmd/record writes. */
const castDir = new URL("public/casts/", root);

/** cast reads the recording public/casts/<name>.cast and its text. */
export function cast(name, where = "a page") {
  checkName("cast", name, where);
  const file = new URL(`${name}.cast`, castDir);
  if (!existsSync(file)) {
    throw new Error(
      `${where}: public/casts/${name}.cast does not exist. Run bash scripts/record.sh ${name}`
    );
  }
  const text = new URL(`${name}.txt`, castDir);
  if (!existsSync(text)) {
    throw new Error(
      `${where}: public/casts/${name}.txt does not exist. Run bash scripts/record.sh ${name}`
    );
  }
  const header = JSON.parse(readFileSync(file, "utf8").split("\n", 1)[0]);
  return { title: header.title ?? name, text: readFileSync(text, "utf8").replace(/\n+$/, "") };
}

/** castMarkdown returns the text of a recording for a Markdown twin. */
export function castMarkdown(name, caption, where) {
  const c = cast(name, where);
  return [
    `Recording: ${caption || c.title}. The commands that it types, and the output that the terminal shows, as text:`,
    "",
    fence("text", c.text),
  ].join("\n");
}

/** The Go files of a tutorial that ::program shows, in order: main.go first. */
function goFiles(dir) {
  const names = readdirSync(dir)
    .filter((f) => f.endsWith(".go") && !f.endsWith("_test.go"))
    .sort();
  return ["main.go", ...names.filter((f) => f !== "main.go")];
}

/**
 * programMarkdown returns the files of the tutorial tutorials/<name>/ and its
 * expected output, as Markdown. The site and the twins use the same text. The
 * code is read from the files, so a page never holds a copy.
 */
export function programMarkdown(name, where = "a page") {
  checkName("program", name, where);
  const dir = new URL(`tutorials/${name}/`, root);
  if (!existsSync(new URL("main.go", dir))) {
    throw new Error(`${where}: tutorials/${name}/main.go does not exist`);
  }
  const out = [];
  for (const file of goFiles(dir)) {
    out.push(
      `The file \`${file}\`:`,
      "",
      fence("go", readFileSync(new URL(file, dir), "utf8")),
      ""
    );
  }
  const expected = new URL("expected.txt", dir);
  if (existsSync(expected)) {
    out.push(
      `The program reads the DSN of the server from the environment. With a server and the files in [tutorials/${name}](${repoURL}/tree/main/tutorials/${name}), \`go run ./${name}\` prints:`,
      "",
      fence("text", readFileSync(expected, "utf8"))
    );
  } else {
    out.push(
      `The program reads the DSN of the server from the environment. This page has no recorded output for it, because the database needs an account or a server that the recordings of this site do not use. The file is in [tutorials/${name}](${repoURL}/tree/main/tutorials/${name}).`
    );
  }
  return out.join("\n").trim();
}

/** releasesFile is the file that `go run ./cmd/gen -releases` writes. */
const releasesFile = new URL("src/data/generated/releases.json", root);

/** releases returns the releases of dbimp, newest first. */
export function releases(where = "a page") {
  if (!existsSync(releasesFile)) {
    throw new Error(
      `${where}: src/data/generated/releases.json does not exist. Run go run ./cmd/gen -releases`
    );
  }
  return JSON.parse(readFileSync(releasesFile, "utf8")).releases;
}

/** releasesMarkdown returns the release notes as Markdown, for a Markdown twin. */
export function releasesMarkdown(limit, where) {
  const all = releases(where);
  const shown = limit ? all.slice(0, Number(limit)) : all;
  return shown
    .map((r) => {
      const body = r.body.replace(/^#{1,3} /gm, "#### ");
      return `### ${r.tag}\n\nReleased on ${r.date}. [The release on GitHub](${r.url}) has its files.\n\n${body}`;
    })
    .join("\n\n");
}

/** attrs reads the attributes of a directive, such as name="x" limit="5". */
export function attrs(text) {
  return Object.fromEntries([...text.matchAll(/([a-z]+)="([^"]*)"/g)].map((m) => [m[1], m[2]]));
}

/**
 * expand returns the Markdown of a page with each directive replaced by its
 * Markdown, for the twins of the pages, for llms-full.txt and for the colors
 * of the code blocks.
 */
export function expand(markdown, where) {
  return markdown.replace(
    /^::(cast|program|driver|drivers|kinds|releases)(?:\[([^\]]*)\])?(?:\{([^}]*)\})?[ \t]*$/gm,
    (_, directive, caption = "", text = "") => {
      const a = attrs(text);
      switch (directive) {
        case "cast":
          return castMarkdown(a.name ?? "", caption, where);
        case "program":
          return programMarkdown(a.name ?? "", where);
        case "driver":
          return driverMarkdown(a.name ?? "", a.part ?? "", where);
        case "drivers":
          return driversMarkdown(where, a.group ?? "");
        case "kinds":
          return kindsMarkdown(where);
        default:
          return releasesMarkdown(a.limit ?? "", where);
      }
    }
  );
}

/** files returns the paths under dir, relative to the root, that end with ext. */
export function files(dir, ext) {
  const path = new URL(dir, root);
  if (!existsSync(path)) return [];
  return readdirSync(path, { recursive: true })
    .map(String)
    .filter((f) => f.endsWith(ext))
    .map((f) => join(dir, f));
}
