// Makes public/og.png, the one picture for link previews (D13): 1200 by 630
// pixels, the text wordmark "dbimp" and one line of text. It is not part of
// the build. Run it when the words change, and commit the PNG.
//
//   node scripts/social.mjs

import { writeFile } from "node:fs/promises";
import sharp from "sharp";

const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="630" viewBox="0 0 1200 630">
  <rect width="1200" height="630" fill="#282c34"/>
  <text x="90" y="290" font-family="DejaVu Sans Mono, monospace" font-size="150" font-weight="700" fill="#56b6c2">dbimp</text>
  <text x="90" y="400" font-family="DejaVu Sans, sans-serif" font-size="46" fill="#abb2bf">database/sql drivers for databases</text>
  <text x="90" y="460" font-family="DejaVu Sans, sans-serif" font-size="46" fill="#abb2bf">that take queries over HTTP</text>
  <text x="90" y="560" font-family="DejaVu Sans Mono, monospace" font-size="30" fill="#7f848e">pure Go · no cgo · dbimp.xoxo.sh</text>
</svg>`;

await writeFile(
  new URL("../public/og.png", import.meta.url),
  await sharp(Buffer.from(svg)).png().toBuffer()
);
console.log("wrote public/og.png");
