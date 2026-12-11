# D9. Every page has a Markdown twin, and the site has llms.txt

Status: Proposed.

Each page has a twin at its address with `.md`, made from the same file with each directive written as Markdown. The twin names the canonical address of its page. `llms.txt` lists the pages with their descriptions, and `llms-full.txt` holds them all. Each page shows a link "View as Markdown" and a `link rel=alternate`. This is a cheap aid for agents and promises no ranking.
