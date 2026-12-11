# D13. One picture serves every link preview

Status: Proposed.

`public/og.png` is 1200 by 630 pixels and is made from the wordmark by `scripts/social.mjs`. Every page names it, with an absolute address, in its OpenGraph and Twitter cards. The picture is a file of the site, so no page loads it from another host.
