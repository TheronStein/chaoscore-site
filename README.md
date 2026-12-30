# ChaosCore

[Visit chaoscore.org](https://chaoscore.org) · [Theron Steinbrecher](https://theronstein.com/projects#code) · Go · templ · SQLite · htmx

[![ChaosCore website artwork](static/img/og.jpg)](https://chaoscore.org)

Explore the studio’s current projects and follow its multiplayer Doom releases back to 2009. The site serves the archive, news and project pages from a single Go executable.

## Inside the site

- **Follow a project from disk to screen.** The [2009 release page](content/pages/chaoscorectf-2009.md) combines Markdown with structured metadata. The [loader](internal/content/load.go) resolves the references and [project views](views/projects.templ) render the catalog.
- **Recover from a failed update.** The [SQLite tests](internal/store/store_test.go) exercise a failed migration, a database from a newer version and atomic replacement of the index.
- **Inspect the homepage effect.** The [transmitter](views/hologram.templ) starts with an SVG emblem. [WebGL rendering](static/js/hologram.js) adds motion on supported devices.

See also the [ChaosCoreCTF map comparison](https://github.com/TheronStein/ChaosCoreCTF) and [Doom Hide and Seek AI](https://github.com/TheronStein/doom-hide-and-seek).

## Run locally

Use Go 1.27.4 or newer. Generated Go views, static files and the public content are included.

```sh
go test ./...
go run . import
go run .
```

Open [127.0.0.1:8090](http://127.0.0.1:8090). The import command validates the content and rebuilds the SQLite index in `data/`. The server also runs this step on startup. Set `DATA_DIR` to use a different writable directory.

The [editing guide](content/README.md) covers Markdown and YAML. Run `templ generate` after editing a `.templ` file. On x86-64 Linux, `nix develop` provides the tools and the `site-dev` live reload command. Use `nix build` to package the server.

This is a public source snapshot. Deployment settings stay outside the project. The site includes [htmx](https://htmx.org/) and font notices under [static](static/). Credits for artwork and game content remain with their creators.
