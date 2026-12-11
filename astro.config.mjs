// @ts-check
import { defineConfig } from "astro/config";
import { satteri } from "@astrojs/markdown-satteri";
import starlight from "@astrojs/starlight";
import starlightLinksValidator from "starlight-links-validator";
import { directives } from "./src/lib/directives.mjs";
import { highlight } from "./src/lib/highlight.mjs";
import { releases } from "./src/lib/releases.mjs";

// SITE_URL is the address that the build is published at. The hosting is set
// up elsewhere (D10), and docs/DEPLOY.md says what the host must do.
const site = process.env.SITE_URL ?? "https://dbimp.xoxo.sh";

export default defineConfig({
  site,
  trailingSlash: "ignore",
  output: "static",
  build: { format: "directory" },
  markdown: {
    processor: satteri({ mdastPlugins: [directives(), releases(), highlight()] }),
  },
  // The bundle of ghostty-web, which plays the recordings, holds its
  // WebAssembly module and is larger than the 500 kB at which Vite warns. A
  // page loads it only when it has a recording (D8).
  vite: { build: { chunkSizeWarningLimit: 1000 } },
  integrations: [
    starlight({
      title: "dbimp",
      description:
        "Go database/sql drivers for databases that take queries over HTTP: pure Go, standard library only, no cgo.",
      favicon: "/favicon.svg",
      social: [{ icon: "github", label: "GitHub", href: "https://github.com/xo/dbimp" }],
      customCss: ["./src/styles/site.css"],
      // The code blocks have the colors of onedark. transit colors the blocks
      // of the languages that it has a grammar for, with src/lib/highlight.mjs
      // (D11). Expressive Code colors the others with the same theme of Shiki,
      // so that every code block looks the same.
      expressiveCode: { themes: ["one-dark-pro"] },
      components: {
        Head: "./src/components/Head.astro",
        Footer: "./src/components/Footer.astro",
      },
      // The picture for link previews is a file of public/ that
      // scripts/social.mjs makes (D13). Its address is absolute, from site.
      head: [
        { tag: "meta", attrs: { property: "og:image", content: new URL("/og.png", site).href } },
        { tag: "meta", attrs: { property: "og:image:width", content: "1200" } },
        { tag: "meta", attrs: { property: "og:image:height", content: "630" } },
        {
          tag: "meta",
          attrs: {
            property: "og:image:alt",
            content: "dbimp: database/sql drivers for databases over HTTP",
          },
        },
        { tag: "meta", attrs: { name: "twitter:image", content: new URL("/og.png", site).href } },
      ],
      // A link to a page that does not exist stops the build. A link to a file
      // of public/ passes. The editor at /admin/ is a directory of public/ that
      // scripts/prepare.mjs makes, and the twins and llms.txt are endpoints of
      // src/pages/, so they are named here.
      plugins: [
        starlightLinksValidator({
          exclude: ({ link }) =>
            link === "/admin" ||
            link === "/admin/" ||
            link === "/llms.txt" ||
            link === "/llms-full.txt" ||
            link === "/robots.txt" ||
            link.startsWith("/casts/") ||
            link.endsWith(".md"),
        }),
      ],
      sidebar: [
        { label: "Get started", items: [{ autogenerate: { directory: "start" } }] },
        { label: "Concepts", items: [{ autogenerate: { directory: "concepts" } }] },
        { label: "Drivers", collapsed: true, items: [{ autogenerate: { directory: "drivers" } }] },
        { label: "Sister drivers", items: [{ autogenerate: { directory: "sisters" } }] },
        { label: "Showcase", items: [{ autogenerate: { directory: "showcase" } }] },
        { label: "Project", items: [{ autogenerate: { directory: "project" } }] },
      ],
    }),
  ],
});
