<!-- content/README.md -->
<!-- System: chaoscore-site -->
<!-- How to write and edit the ChaosCore website's content: pages, posts, settings, images. -->

# Writing the ChaosCore website

Everything a visitor reads lives in this folder, as Markdown and YAML files.
These files are the only source of truth. The server reads them at every start
and builds a SQLite database from them (`data/content.db`). The database is a
derived index: never edit it, delete it whenever you like, it is rebuilt.

Use **Al Dente** and **Lexi Mayfield** for all credits, including historical
releases and imported map lists. The importer flags retired names in YAML,
pages and posts, including drafts. Run `go test ./...` before publishing to
check templates, captions and generator scripts too. Check artwork and audio
when preparing new media.

```
content/
├── data/
│   ├── site.yaml     site name, nav, footer, index page headings, 404 text, hns_url
│   ├── home.yaml     home page text
│   └── images.yaml   named images that pages and posts can share
├── pages/            one file per page: pages/{slug}.md  -> /{slug}
├── posts/            one file per news post: posts/YYYY-MM-DD-{slug}.md -> /news/{slug}
└── media/            your own pictures, served at /media/... (create it when needed)
```

## Daily use

```bash
site-dev                              # live preview on http://127.0.0.1:8190; saving a file reloads the browser
go run . new post "Rift Strike beta"  # writes posts/2026-12-18-rift-strike-beta.md
go run . new page "Rift Strike" --template game   # writes pages/rift-strike.md
go run . import                       # check every file; exits non-zero and lists every error
```

New files start with `draft: true`: they are hidden on the site until you remove
that line. To see drafts while writing, run with `SHOW_DRAFTS=1`
(`SHOW_DRAFTS=1 site-dev`).

Mistakes are loud on purpose. A misspelt key, a missing title or an image that
does not exist stops the import (and the server start) with a message naming
the file and the field, for example:

```
pages/about.md: line 4: field colour not found in type page frontmatter
posts/2026-12-18-hello.md: title: required
pages/rift-strike.md: hero: no image named "rift" in data/images.yaml
```

## File format

A page or post is YAML frontmatter between two `---` lines, then the body in
Markdown:

```markdown
---
title: Rift Strike
template: game
summary: One sentence for cards and search engines.
---

The body, in **Markdown**.
```

YAML tips: put text in quotes when it contains `: ` (a colon and a space) or
starts with a special character such as `{`, `[`, `*`, `&`, `#` or a quote:
`title: "Placeholder: a short update"`.

### Markdown body

GitHub-flavoured Markdown: headings, **bold**, *italic*, links, lists, tables,
`code`, fenced code blocks, `***` for a rule. Headings get ids automatically
(`## The betas` → `id="the-betas"`), so you can link to `/history#the-betas`.
Straight quotes and apostrophes become typographic ones (`it's` → `it’s`),
`--` becomes an en dash and `...` an ellipsis.

Raw HTML is allowed in the body (only you write these files, so it is trusted
as-is). Use it for what Markdown cannot say, such as a quote with its source or
a picture with a caption:

```html
<blockquote><p>The quote.</p><cite>Who said it</cite></blockquote>

<figure><img src="/media/picture.webp" alt="What it shows." width="1200" height="675" loading="lazy"><figcaption>Caption</figcaption></figure>
```

Leave a blank line before and after an HTML block.

### Arena links

Use `{{arena_url}}` for the standalone game site, including deep links such as `{{arena_url}}/league` and `{{arena_url}}/#maps`. Set `ARENA_URL` at deployment to override the local address in `data/site.yaml`.

### Settings in text: `{{hns_url}}`

Write `{{hns_url}}` wherever you link to the Hide and Seek site (in a body or a
link `url:`, in quotes in YAML: `url: "{{hns_url}}"`). It is replaced by
`hns_url` from `data/site.yaml`, or by the `HNS_URL` environment variable when
that is set. **Before deploying, change `hns_url` (or set `HNS_URL`) to the real
domain**: it currently points at the local preview, `http://127.0.0.1:8291`.

## Pages: `pages/{slug}.md`

The file name is the address: `pages/history.md` → `/history`. Use lower-case
letters, digits and hyphens. `projects`, `news`, `static`, `media` and
`healthz` are taken by the site itself.

| Field | Required | Meaning |
|-------|----------|---------|
| `title` | yes | Page title |
| `template` | yes | Layout: `game`, `article`, `info` or `gallery` (below) |
| `tagline` | | One line under the title (the kicker on info/gallery pages) |
| `summary` | | Plain text: the lede, cards and the search-engine description |
| `hero` | | The main image (see Images) |
| `gallery` | | List of images |
| `links` | | Buttons: list of `{label, url}`; the first is the bright one. A `url` starting with `/` stays on this site |
| `nav` | | `true` puts the page in the header and footer nav |
| `nav_order` | | Position in the nav: Projects is 10, News is 30 |
| `nav_title` | | Shorter label for the nav (default: `title`) |
| `draft` | | `true` hides the page (shown with `SHOW_DRAFTS=1`) |
| `game` | game only | The game block (below) |

### `template: game` — a project

Game pages are the projects: listed on `/projects`, on the home page (games
with `current: true` under "Now transmitting", the others on the History
timeline, newest first) and linked to each other with Previous / Next.

```markdown
---
title: ChaosCoreCTF II
template: game
tagline: Capture the flag for Doom multiplayer.
summary: A capture-the-flag map pack for Doom multiplayer.
hero: ctf-courtyard
gallery: [ctf-emblem-hall, ctf-water-cave]
links:
  - label: Read the Cacowards write-up
    url: https://www.doomworld.com/22years/multi.php
game:
  kind: Doom multiplayer map pack   # chip next to the year
  year: "2015"                      # release year, or Now; sorts the timeline
  status: Released                  # shown instead of the year while current
  current: false                    # true: in development now
  facts:                            # the spec sheet
    - label: Mode
      value: Capture the flag
  award:                            # optional badge with its source
    title: Multiplayer Award
    event: Cacowards 2015
    source: {label: "Doomworld: The 22nd Annual Cacowards", url: https://www.doomworld.com/22years/multi.php}
  quote:                            # optional pull quote
    text: This is most certainly the best looking CTF mapset so far.
    author: dew, Doomworld Cacowards 2015
    source: {label: "Doomworld: The 22nd Annual Cacowards", url: https://www.doomworld.com/22years/multi.php}
  plan: ctf-plan                    # optional top-down map, drawn as a blueprint
  stat:                             # optional big number on the timeline
    value: "30"
    note: Capture-the-flag maps in the 2015 release.
---

Body text.
```

`year` is required in the `game:` block. Put it in quotes (`"2015"`).

To feature a trailer on the game page and the current game's homepage image,
add an optional link inside `game`. The Arena trailer uses the configured Arena
host so the same link works in preview and production.

```yaml
  trailer:
    label: Watch MLC trailer
    url: "{{arena_url}}/league#trailer"
```

### `template: article` — long text

Hero image band with the title, then `summary` as the lede, the body and the
`links` buttons. Example: `pages/history.md`.

### `template: info` — a short page

Title band (`tagline` as the kicker), text beside the `hero` picture, `links`
buttons. Example: `pages/about.md`.

### `template: gallery` — a picture wall

Title band with `tagline` and `summary`, an optional body, then every image in
`gallery`. Example: `pages/gallery.md`.

## Posts: `posts/YYYY-MM-DD-{slug}.md`

The file name gives the date and the address:
`posts/2026-12-18-rift-strike-beta.md` → `/news/rift-strike-beta`, dated
18 December 2026. The newest posts are listed first on `/news`; the two newest
are on the home page.

| Field | Required | Meaning |
|-------|----------|---------|
| `title` | yes | Post title |
| `date` | | `YYYY-MM-DD`; overrides the date in the file name |
| `summary` | | Plain text: the lede, cards and the search-engine description |
| `cover` | | Image for the card and the title band |
| `tags` | | List of words, e.g. `[Devlog, Maps]` |
| `draft` | | `true` hides the post |
| `placeholder` | | `true` marks sample content: the post shows the notice from `site.yaml`, and the `Placeholder` tag is drawn as a warning chip |

```markdown
---
title: Rift Strike beta
summary: The first public beta is out.
cover: hns-redlight
tags: [Devlog]
---

The body.
```

The two posts here now are placeholders (`placeholder: true`). Delete them
once real posts exist.

## Images

An image field (`hero`, `cover`, `gallery` entries, `game.plan`) is either a
**name** from `data/images.yaml` or written out in full:

```yaml
hero: ctf-courtyard          # a name from data/images.yaml

hero:                        # or in full
  src: /media/rift-strike-arena.webp
  alt: What the picture shows, for people who cannot see it.
  caption: Rift Strike · arena     # optional caption bar

hero:                        # or a named image with some fields changed
  use: ctf-courtyard
  caption: The courtyard at dusk
```

- `src` starts with `/static/` (the site's own art in `static/img/`) or
  `/media/` (your pictures: put the file in `content/media/`, e.g.
  `content/media/rift-strike-arena.webp` → `/media/rift-strike-arena.webp`).
- `width` and `height` are read from the file (PNG, JPEG, GIF, WebP). Give them
  yourself only for SVGs or pictures on another site (`https://...`).
- A missing file is an error.
- Use WebP or JPEG around 1200 pixels wide for screenshots.
- Images in `data/images.yaml` are reusable by name; changing one there changes
  it on every page that uses it.

## Settings: `data/site.yaml` and `data/home.yaml`

`site.yaml`: `name`, `tagline`, `description` (search engines, the home page),
`hns_url`, `nav` (fixed entries `{label, href, order}`; pages with `nav: true`
join them), `footer_note` (HTML), the title bands of `/projects` and `/news`
(`projects:` / `news:` with `number`, `kicker`, `title`, `lede`, `description`),
the 404 page (`not_found:` with `kicker`, `title`, `text`, `button`,
`description`) and `placeholder_notice` (HTML).

`home.yaml`: `eyebrow`, `title` (the wordmark's alt text), `lede` (HTML),
`actions` (buttons), `readouts` (the label/value row), and the kicker and title
of each home section (`now_*`, `history_*` with `history_lede`, `news_*`). The
game panels, timeline and news cards come from the pages and posts.

Each file is checked as strictly as the pages: unknown keys are errors.
