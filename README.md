# Building the Science of AI Evaluation

Website for **Building the Science of AI Evaluation: An Interdisciplinary Visioning Symposium**, a Spring Symposium on developing AI evaluation as a coherent, hypothesis-driven, predictive scientific field.

**Live site:** https://science-of-ai-eval.github.io/

## About the symposium

The symposium brings together researchers from AI, machine learning, statistics, causal inference, cognitive and social science, decision theory, and other disciplines to examine the scientific foundations of AI evaluation, identify emerging best practices, and formulate an interdisciplinary research agenda. A principal outcome will be a publicly available vision report.

## Repository contents

| File | Purpose | Edit it? |
|------|---------|----------|
| `index.md` | All of the site's text, in Markdown | **Yes** — this is the file to edit |
| `_layouts/default.html` | Page design: menu, header, colors, cards | Rarely |
| `_config.yml` | Build settings | No |
| `README.md` | This file (not shown on the site) | As needed |

GitHub Pages builds the site from `index.md` automatically; there is no HTML to edit.

## Updating the site

1. Open `index.md` on GitHub and click the pencil icon (**Edit this file**).
2. Make your changes (see the formatting guide below). The **Preview** tab shows roughly how the text will look.
3. Click **Commit changes**. The live site updates within a few minutes.
4. To confirm, open the **Actions** tab: the newest "pages build and deployment" run should have a green check. If you commit several times in a row, earlier runs may show as *cancelled*; that is normal, only the newest run matters.

### Formatting guide

- **Title, dates and venue** are in the block at the very top of `index.md`, between the two `---` lines. Edit the text after each colon, for example `dates: March 22–24, 2027`.
- **Section headings** start with `##` (e.g. `## Program`). Keep these as they are: the menu links at the top of the page point to *Call for Papers*, *Speakers* and *Program*.
- **Subheadings** start with `###` (e.g. `### Important Dates`).
- **Placeholder boxes** are lines starting with `>`, for example `> Program – TBD`. Replace the whole line with real content when it's ready.
- **Speakers and organizers** are one bullet per person and show up as cards:
  ```
  - **Name** *Role (optional)* Institution
  ```
  To add speakers, replace the placeholder line under `## Speakers` with bullets in this format.
- **Links:** `[Submission site](https://example.org)`
- **Tables** (such as Important Dates) use `|` between columns; edit the text between the bars and keep the bars in place.

### If something goes wrong

- **Page didn't change:** wait a few minutes, then hard-refresh (Ctrl+Shift+R, or Cmd+Shift+R on a Mac).
- **Newest build failed:** open the failed run in the **Actions** tab to see the error, or click **Re-run all jobs**. A common cause is a broken top block, such as a missing `---` line or a missing colon.
- **Undo a change:** open `index.md` → **History**, find the earlier version, and copy its text back in.
- Do not add an `index.html` file to the repository; it would replace the Markdown page.

## Access

To edit, you need a GitHub account with access to this repository. Ask an organization owner to invite you via the organization's **People → Invite member**.
