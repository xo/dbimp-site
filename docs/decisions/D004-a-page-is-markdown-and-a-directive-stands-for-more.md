# D4. A page is Markdown, and a directive stands for more

Status: Proposed.

A page is a `.md` file and imports no component. Anything more than Markdown is a leaf directive on a line of its own, such as `::program{name="x"}`. Each directive has a function that writes Markdown for the twins and a plugin that writes the page, and an editor component in `cms/editor.js`. The three change together. This keeps the web editor able to open every page.
