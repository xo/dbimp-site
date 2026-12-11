// The Satteri plugin that shows the directives of the pages (D4). The
// directives are listed in src/lib/expand.mjs, which also writes their
// Markdown for the twins of the pages. Here the plugin turns each one into
// what a page shows:
//
//   ::cast        a figure that src/scripts/cast.ts plays in a terminal, with
//                 the commands and the output as text under it
//   ::program     the files of a tutorial and its output, as Markdown
//   ::driver      the facts of a driver, as Markdown
//   ::drivers     the grid of the drivers
//   ::kinds       the table of the kinds of type
//
// A wrong directive stops the build. See docs/CONTENT.md.

import { fileURLToPath } from "node:url";
import {
  cast,
  driverMarkdown,
  driversHTML,
  escape,
  kindsMarkdown,
  programMarkdown,
} from "./expand.mjs";

const posterRE = /^\d{1,2}:\d{2}$/;

/**
 * castHTML returns the figure of a recording. src/scripts/cast.ts plays it.
 * The figure holds the commands and the output of the recording as text, so
 * that a reader who does not play it, and a program that reads the page, see
 * them.
 */
export function castHTML(name, caption, poster, where) {
  const c = cast(name, where);
  if (poster !== "" && !posterRE.test(poster)) {
    throw new Error(`${where}: ::cast poster must be M:SS, not ${poster}`);
  }
  const src = `/casts/${name}.cast`;
  const attrs = [`class="dbimp-cast"`, `data-cast="${src}"`];
  if (poster !== "") attrs.push(`data-poster="npt:${poster}"`);
  const label = caption === "" ? c.title : caption;
  return (
    `<figure ${attrs.join(" ")}>` +
    `<div class="dbimp-cast__player not-content"><a href="${src}">${escape(label)}</a></div>` +
    `<figcaption>${escape(label)}</figcaption>` +
    `<details class="dbimp-cast__text not-content"><summary>The commands and the output as text</summary>` +
    `<pre><code>${escape(c.text)}</code></pre></details>` +
    `</figure>`
  );
}

/**
 * The Satteri plugin of the directives.
 *
 * @returns {NonNullable<import("@astrojs/markdown-satteri").SatteriProcessorOptions["mdastPlugins"]>[number]}
 */
export function directives() {
  return {
    name: "dbimp-directives",
    leafDirective(node, ctx) {
      const where = ctx.fileURL ? fileURLToPath(ctx.fileURL) : "a page";
      const name = node.attributes?.name ?? "";
      switch (node.name) {
        case "cast":
          return {
            type: "html",
            value: castHTML(
              name,
              ctx.textContent(node).trim(),
              node.attributes?.poster ?? "",
              where
            ),
          };
        case "program":
          return { raw: programMarkdown(name, where), mdxExpressions: false };
        case "driver":
          return {
            raw: driverMarkdown(name, node.attributes?.part ?? "", where),
            mdxExpressions: false,
          };
        case "drivers":
          return { type: "html", value: driversHTML(where, node.attributes?.group ?? "") };
        case "kinds":
          return { raw: kindsMarkdown(where), mdxExpressions: false };
      }
    },
  };
}
