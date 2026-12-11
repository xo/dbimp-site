// The editor components of the site, for the Markdown body of a page. Each
// one turns a directive of the Markdown into a form and back. Each directive
// is one that src/lib/expand.mjs and src/lib/directives.mjs read. When you
// add or change a directive, change this file in the same change (D4). See
// docs/CONTENT.md.

/** escape returns s with the characters that HTML reads replaced. */
function escape(s) {
  return String(s ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

const nameField = (label) => ({
  name: "name",
  label,
  widget: "string",
  pattern: ["^[a-z0-9][a-z0-9-]*(/[a-z0-9][a-z0-9-]*)*$", "Use a-z, 0-9, - and /"],
});

// ::cast[caption]{name="first-program" poster="0:12"}
CMS.registerEditorComponent({
  id: "cast",
  label: "Recording",
  fields: [
    nameField("Recording (the file name in public/casts, without .cast)"),
    { name: "caption", label: "Caption", widget: "string", required: false },
    {
      name: "poster",
      label: "Frame to show before it plays (M:SS)",
      widget: "string",
      required: false,
      pattern: ["^\\d{1,2}:\\d{2}$", "Use M:SS, such as 0:12"],
    },
  ],
  pattern: /^::cast\[([^\]\n]*)\]\{name="([a-z0-9-]+)"(?: poster="(\d{1,2}:\d{2})")?\}$/m,
  fromBlock: (match) => ({ caption: match[1], name: match[2], poster: match[3] ?? "" }),
  toBlock: ({ name, caption, poster }) =>
    `::cast[${(caption ?? "").replaceAll("]", "")}]{name="${name ?? ""}"${poster ? ` poster="${poster}"` : ""}}`,
  toPreview: ({ name, caption }) =>
    `<p><strong>Recording ${escape(name)}</strong>: ${escape(caption)}</p>`,
});

// ::program{name="first-program"}
CMS.registerEditorComponent({
  id: "program",
  label: "Program of a tutorial",
  fields: [nameField("Tutorial (a folder of tutorials/)")],
  pattern: /^::program\{name="([a-z0-9/-]+)"\}$/m,
  fromBlock: (match) => ({ name: match[1] }),
  toBlock: ({ name }) => `::program{name="${name ?? ""}"}`,
  toPreview: ({ name }) =>
    `<p><strong>The files of tutorials/${escape(name)}/ and its output</strong></p>`,
});

// ::driver{name="clickhouse" part="start"}
CMS.registerEditorComponent({
  id: "driver",
  label: "Facts of a driver",
  fields: [
    nameField("Driver (the name that it registers)"),
    {
      name: "part",
      label: "Part",
      widget: "select",
      options: [
        { label: "Install, import and DSN", value: "start" },
        { label: "Try it with dbrun", value: "try" },
        { label: "Options, types, features and links", value: "reference" },
        { label: "All of them", value: "" },
      ],
      default: "",
      required: false,
    },
  ],
  pattern: /^::driver\{name="([a-z0-9-]+)"(?: part="(start|try|reference)")?\}$/m,
  fromBlock: (match) => ({ name: match[1], part: match[2] ?? "" }),
  toBlock: ({ name, part }) => `::driver{name="${name ?? ""}"${part ? ` part="${part}"` : ""}}`,
  toPreview: ({ name, part }) =>
    `<p><strong>Facts of the driver ${escape(name)}</strong> ${escape(part)}</p>`,
});

// ::drivers{group="sister"}
CMS.registerEditorComponent({
  id: "drivers",
  label: "Grid of the drivers",
  fields: [
    {
      name: "group",
      label: "Group",
      widget: "select",
      options: [
        { label: "Every driver", value: "" },
        { label: "The drivers of dbimp", value: "dbimp" },
        { label: "The sister drivers", value: "sister" },
      ],
      default: "",
      required: false,
    },
  ],
  pattern: /^::drivers(?:\{group="(dbimp|sister)"\})?$/m,
  fromBlock: (match) => ({ group: match[1] ?? "" }),
  toBlock: ({ group }) => (group ? `::drivers{group="${group}"}` : "::drivers"),
  toPreview: ({ group }) => `<p><strong>The grid of the drivers</strong> ${escape(group)}</p>`,
});

// ::kinds
CMS.registerEditorComponent({
  id: "kinds",
  label: "Table of the kinds of type",
  fields: [],
  pattern: /^::kinds$/m,
  fromBlock: () => ({}),
  toBlock: () => "::kinds",
  toPreview: () => "<p><strong>The table of the kinds of type</strong></p>",
});

// ::releases{limit="10"}
CMS.registerEditorComponent({
  id: "releases",
  label: "Release notes",
  fields: [
    {
      name: "limit",
      label: "Newest releases to show (empty for all)",
      widget: "string",
      required: false,
    },
  ],
  pattern: /^::releases(?:\{limit="([1-9][0-9]*)"\})?$/m,
  fromBlock: (match) => ({ limit: match[1] ?? "" }),
  toBlock: ({ limit }) => (limit ? `::releases{limit="${limit}"}` : "::releases"),
  toPreview: () => "<p><strong>The release notes of dbimp</strong></p>",
});
