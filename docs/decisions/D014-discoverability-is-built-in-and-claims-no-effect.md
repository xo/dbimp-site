# D14. Discoverability is built in, and the site claims no effect

Status: Proposed.

The site makes itself easy to find by plain means: static HTML, one canonical address with the final slash, a real 404, a sitemap named in `robots.txt`, a title and a description of its own for each page, JSON-LD, and a page for each database. `robots.txt` allows every crawler, names the search crawlers of the main engines and assistants, and does not block the crawlers that train models, because dbimp is open source. `scripts/check-dist.mjs` checks each of these. The site uses no analytics script. The steps that only a maintainer can do are in `docs/DEPLOY.md`. The site promises no rank and no visit.
