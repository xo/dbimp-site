# D19. GitHub Pages serves the site

Status: Decided. Amends D10.

The maintainer decided on 2026-12-11 that GitHub Pages serves the site at `https://dbimp.xoxo.sh`. The other session set up the host, the DNS and the certificate, and GitHub Pages takes its files from a workflow.

The job `deploy` of `.github/workflows/site.yml` publishes `dist/` after the job `check` passes. It runs only for a push to `main`, and only when the variable `PAGES_ENABLED` of the repository is `true`. A pull request builds and checks the site and publishes nothing. `public/CNAME` holds `dbimp.xoxo.sh`. See docs/DEPLOY.md.
