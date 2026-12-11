# D6. The pages load nothing from another host

Status: Proposed.

No page loads a font, a script, a style, an image, a frame or a media file from another host, and no page has an analytics script. Fonts and the scripts of the player come from npm packages and are copied into the build. `scripts/check-dist.mjs` checks the built pages. A link that a reader follows is not a load. The web editor at `/admin/` is the one exception.
