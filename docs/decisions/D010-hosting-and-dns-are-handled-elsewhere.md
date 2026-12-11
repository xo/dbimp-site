# D10. Hosting and DNS are handled elsewhere

Status: Decided. Amended by D19.

Another session sets up the host and the DNS of `dbimp.xoxo.sh`. This repository sets the `SITE_URL` default, writes `public/CNAME`, and documents in `docs/DEPLOY.md` what the host must do. The workflow of this repository builds and checks the site and publishes nothing.
