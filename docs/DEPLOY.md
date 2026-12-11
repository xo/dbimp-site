# Building, publishing and being found

The site is static. `pnpm build` writes it to `dist/`. Any web server can serve
that folder. GitHub Pages serves `https://dbimp.xoxo.sh` (D19). Another
session set up the DNS and the certificate (D10). This repository keeps the
address right and publishes the build:

- `SITE_URL` defaults to `https://dbimp.xoxo.sh` in `astro.config.mjs`. Every
  absolute address in the pages, the sitemap, `robots.txt`, `llms.txt` and the
  twins comes from it.
- `public/CNAME` holds `dbimp.xoxo.sh`, for a host that reads it.
- `.github/workflows/site.yml` builds the site and checks it. On a push to
  `main`, its job `deploy` publishes `dist/` to GitHub Pages, when the variable
  `PAGES_ENABLED` of the repository is `true`. The source of GitHub Pages must
  be "GitHub Actions".

## What the host must do

- Serve `dist/` as it is, with the final slash form of each address
  (`/concepts/dsn/`). Redirect the form without the slash to the form with it.
- Answer a missing address with `dist/404.html` and the status 404.
- Serve `.md` files as `text/markdown` and `.txt` files as `text/plain`, both in
  UTF-8.
- Serve `/_astro/` with `Cache-Control: public, max-age=31536000, immutable`. The
  file names hold a hash.
- Serve the HTML pages, `sitemap-*.xml`, `robots.txt`, `llms.txt` and the
  recordings with `Cache-Control: no-cache`, so a new build shows at once.
- Serve over HTTPS only.

## The editor

The web editor at `/admin/` needs a service that signs an editor in to GitHub.
Set `CMS_AUTH_URL` for the build to its address. Without it, an editor signs
in with a GitHub token. The service is outside this repository.

## Being found

The build makes the pieces of discoverability, and `scripts/check-dist.mjs`
checks them (D14):

- Every page is static HTML with one canonical address on `dbimp.xoxo.sh`, with
  the final slash, a title and a description of its own, and OpenGraph and
  Twitter cards that use the one picture `public/og.png`. A missing address
  gives a real 404.
- The sitemap is `sitemap-index.xml`, and `robots.txt` names it. `robots.txt`
  allows every crawler and names the search crawlers of Google, Bing, OpenAI,
  Anthropic and Perplexity. It does not block the crawlers that train models,
  because dbimp is open source.
- Each page has JSON-LD: `SoftwareSourceCode` on the home page, `TechArticle` on
  the others, and `BreadcrumbList`.
- `llms.txt` and `llms-full.txt` list the pages for agents, and each page has a
  Markdown twin with a visible link "View as Markdown". `llms.txt` is a cheap
  aid. No one has shown that it changes a ranking.
- A page loads the player of recordings only when it has a recording.

Nothing here promises a rank or a visit. Only the maintainers can do the next
steps, which are listed here and in BACKLOG:

1. Prove ownership of `dbimp.xoxo.sh` in Google Search Console and in Bing
   Webmaster Tools. Use a DNS record. A subdomain is a site of its own for a
   search engine.
2. Submit `https://dbimp.xoxo.sh/sitemap-index.xml` in both.
3. Set the homepage of `xo/dbimp` on GitHub to `https://dbimp.xoxo.sh`.
4. Link the site from the READMEs of `dbimp` and `usql`, and ask the sibling
   sites of `xoxo.sh` for a link.
5. Add the module to awesome-go only if its rules for scope fit.
6. Announce a release on r/golang and in Golang Weekly.
7. Measure with Search Console, Bing Webmaster Tools and the logs of the server,
   for example with GoAccess. Use no third party analytics script on a page.

`scripts/indexnow.mjs` can tell Bing and others about changed pages with the
IndexNow protocol. It is not part of the build and it is optional. It makes a
random key, writes `public/<key>.txt`, and sends the addresses of the pages that
you name. Run it by hand after a publish.
