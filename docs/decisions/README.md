# Decisions

Every decision of this project is a file in this folder, one per decision,
named by its number and its title. This table is the index. Find the number
here, then open the file.

Each file opens with its status. "Decided" means a maintainer chose it.
"Proposed" means an agent suggested it and no maintainer has confirmed it.
"Open" means nobody has chosen yet. A decision that changes an earlier one says
so in its status, as "Amends D5", and the earlier one says it back, as
"Amended by D8". Read the status before the decision.

A new decision gets the next number and a file of its own, named
`D<nnn>-<title>.md` with the number in three digits. Add its row here.

dbimp, `dburl`, `dbmeta` and usql keep their own decision logs with the same
numbering. A reference to one of theirs names the repository, as in "dbimp D35".

| #                                                                          | Decision                                                     | Status                   |
| -------------------------------------------------------------------------- | ------------------------------------------------------------ | ------------------------ |
| [D1](D001-every-xo-repository-is-set-up-for-coding-agents-the-same-way.md) | Every xo repository is set up for coding agents the same way | Decided                  |
| [D2](D002-the-site-is-static-and-its-pages-are-in-this-repository.md)      | The site is static, and its pages are in this repository     | Proposed                 |
| [D3](D003-astro-and-starlight-build-the-site.md)                           | Astro and Starlight build the site                           | Proposed                 |
| [D4](D004-a-page-is-markdown-and-a-directive-stands-for-more.md)           | A page is Markdown, and a directive stands for more          | Proposed                 |
| [D5](D005-a-program-makes-the-recordings-from-scripts.md)                  | A program makes the recordings from scripts                  | Proposed. Amended by D8  |
| [D6](D006-the-pages-load-nothing-from-another-host.md)                     | The pages load nothing from another host                     | Proposed                 |
| [D7](D007-the-facts-of-the-drivers-are-generated.md)                       | The facts of the drivers are generated                       | Proposed                 |
| [D8](D008-the-recordings-play-in-ghostty-web.md)                           | The recordings play in ghostty-web                           | Proposed. Amends D5      |
| [D9](D009-every-page-has-a-markdown-twin-and-llms-txt.md)                  | Every page has a Markdown twin, and the site has llms.txt    | Proposed                 |
| [D10](D010-hosting-and-dns-are-handled-elsewhere.md)                       | Hosting and DNS are handled elsewhere                        | Decided. Amended by D19  |
| [D11](D011-the-code-has-the-colors-of-transit.md)                          | The code has the colors of transit                           | Proposed                 |
| [D12](D012-the-wordmark-is-text-and-the-logo-is-open.md)                   | The wordmark is text, and the logo is open                   | Proposed. Amended by D20 |
| [D13](D013-one-picture-serves-every-link-preview.md)                       | One picture serves every link preview                        | Proposed                 |
| [D14](D014-discoverability-is-built-in-and-claims-no-effect.md)            | Discoverability is built in, and the site claims no effect   | Proposed                 |
| [D15](D015-the-repository-takes-discussions-only.md)                       | The repository takes discussions only                        | Decided                  |
| [D16](D016-four-sister-drivers-are-shown-like-the-drivers-of-dbimp.md)     | Four sister drivers are shown like the drivers of dbimp      | Proposed                 |
| [D17](D017-every-driver-page-says-how-to-try-it-with-dbrun.md)             | Every driver page says how to try it with dbrun              | Proposed                 |
| [D18](D018-the-tutorials-are-a-module-and-run-for-real.md)                 | The tutorials are a module, and they run for real            | Proposed                 |
| [D19](D019-github-pages-serves-the-site.md)                                | GitHub Pages serves the site                                 | Decided. Amends D10      |
| [D20](D020-dbimp-has-no-logo.md)                                           | dbimp has no logo                                            | Decided. Amends D12      |
