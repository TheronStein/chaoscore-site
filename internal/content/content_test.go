// internal/content/content_test.go
// System: chaoscore-site
// Tests for the content loader (frontmatter, strict keys, required fields, file names, images, settings) and the content database.
package content

import (
	"bytes"
	"image"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

const siteYAML = "name: Test\nhns_url: https://hns.test\nnav:\n  - {label: News, href: /news, order: 30}\n"

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// tree returns a minimal valid content tree plus the given files.
func tree(files map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{
		"data/site.yaml": {Data: []byte(siteYAML)},
		"data/home.yaml": {Data: []byte("eyebrow: Hello\n")},
	}
	for name, data := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(data)}
	}
	return fsys
}

func load(t *testing.T, files map[string]string) (*Bundle, error) {
	t.Helper()
	static := fstest.MapFS{"img/a.png": {Data: pngBytes(t, 40, 30)}}
	return Load(Source{Files: tree(files), Static: static})
}

func mustLoad(t *testing.T, files map[string]string) *Bundle {
	t.Helper()
	b, err := load(t, files)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func wantErr(t *testing.T, files map[string]string, parts ...string) {
	t.Helper()
	_, err := load(t, files)
	if err == nil {
		t.Fatalf("no error, want one mentioning %q", parts)
	}
	for _, p := range parts {
		if !strings.Contains(err.Error(), p) {
			t.Fatalf("error %q does not mention %q", err, p)
		}
	}
}

func TestValidPage(t *testing.T) {
	b := mustLoad(t, map[string]string{
		"data/images.yaml": "shot:\n  src: /static/img/a.png\n  alt: A shot\n",
		"pages/ctf.md": `---
title: CTF
template: game
summary: A map pack.
hero: shot
gallery:
  - {use: shot, alt: Other alt, caption: Cap}
links:
  - {label: Elsewhere, url: "{{hns_url}}/x"}
nav: true
nav_order: 5
game:
  kind: Map pack
  year: "2015"
  facts: [{label: Mode, value: CTF}]
  award: {title: Award, event: Cacowards, source: {label: DW, url: https://dw.test}}
---

## Heading

It's *here*, [linked]({{hns_url}}).
`,
	})
	if len(b.Pages) != 1 {
		t.Fatalf("pages = %d", len(b.Pages))
	}
	p := b.Pages[0]
	if p.Slug != "ctf" || p.Title != "CTF" || p.Template != TemplateGame || !p.ShowInNav || p.NavOrder != 5 {
		t.Errorf("page = %+v", p)
	}
	if p.Hero.Src != "/static/img/a.png" || p.Hero.Width != 40 || p.Hero.Height != 30 || p.Hero.Alt != "A shot" {
		t.Errorf("hero = %+v (size should come from the file)", p.Hero)
	}
	if g := p.Gallery; len(g) != 1 || g[0].Src != "/static/img/a.png" || g[0].Alt != "Other alt" || g[0].Caption != "Cap" || g[0].Width != 40 {
		t.Errorf("gallery[0] = %+v (named image with overrides)", g)
	}
	if p.Links[0].URL != "https://hns.test/x" {
		t.Errorf("link = %q", p.Links[0].URL)
	}
	if p.Game == nil || p.Game.Year != "2015" || p.Game.Facts[0].Value != "CTF" || p.Game.Award.Event != "Cacowards" {
		t.Errorf("game = %+v", p.Game)
	}
	for _, want := range []string{`<h2 id="heading">Heading</h2>`, "It&rsquo;s <em>here</em>", `<a href="https://hns.test">linked</a>`} {
		if !strings.Contains(p.BodyHTML, want) {
			t.Errorf("body %q lacks %q", p.BodyHTML, want)
		}
	}
}

func TestUnknownKey(t *testing.T) {
	wantErr(t, map[string]string{"pages/a.md": "---\ntitle: A\ntemplate: info\ncolour: red\n---\n"},
		"pages/a.md", "field colour not found")
	wantErr(t, map[string]string{"pages/a.md": "---\ntitle: A\ntemplate: info\nhero: {src: /static/img/a.png, size: 3}\n---\n"},
		"pages/a.md", "field size not found in image")
	wantErr(t, map[string]string{"pages/a.md": "---\ntitle: A\ntemplate: game\ngame: {year: '1', engine: x}\n---\n"},
		"pages/a.md", "field engine not found")
	wantErr(t, map[string]string{"data/site.yaml": siteYAML + "colour: red\n"}, "data/site.yaml", "field colour not found")
}

func TestMissingTitle(t *testing.T) {
	wantErr(t, map[string]string{"pages/a.md": "---\ntemplate: info\n---\nBody\n"}, "pages/a.md: title: required")
	wantErr(t, map[string]string{"posts/2026-01-02-a.md": "---\nsummary: x\n---\n"}, "posts/2026-01-02-a.md: title: required")
	wantErr(t, map[string]string{"pages/a.md": "---\ntitle: A\n---\n"}, "pages/a.md: template: required")
	wantErr(t, map[string]string{"pages/a.md": "---\ntitle: A\ntemplate: game\n---\n"}, "pages/a.md: game: required")
	wantErr(t, map[string]string{"pages/a.md": "title: A\n"}, "pages/a.md", "must start with a ---")
}

func TestSlugAndDateFromFileName(t *testing.T) {
	b := mustLoad(t, map[string]string{
		"posts/2026-03-04-hello-world.md": "---\ntitle: Hello\n---\nHi\n",
		"posts/2026-05-06-later.md":       "---\ntitle: Later\ndate: 2026-07-08\n---\n",
	})
	if len(b.Posts) != 2 {
		t.Fatalf("posts = %d", len(b.Posts))
	}
	// Newest first; the frontmatter date overrides the file name's.
	if p := b.Posts[0]; p.Slug != "later" || !p.Date.Equal(time.Date(2026, 7, 8, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("first post = %s %s", p.Slug, p.Date)
	}
	if p := b.Posts[1]; p.Slug != "hello-world" || !p.Date.Equal(time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("second post = %s %s", p.Slug, p.Date)
	}
	wantErr(t, map[string]string{"posts/hello.md": "---\ntitle: Hello\n---\n"}, "posts/hello.md", "YYYY-MM-DD-slug.md")
	wantErr(t, map[string]string{"pages/Big Page.md": "---\ntitle: A\ntemplate: info\n---\n"}, "pages/Big Page.md", "slug")
	wantErr(t, map[string]string{"pages/news.md": "---\ntitle: A\ntemplate: info\n---\n"}, "/news is a route")
}

func TestImagesAndSettings(t *testing.T) {
	wantErr(t, map[string]string{"pages/a.md": "---\ntitle: A\ntemplate: info\nhero: nope\n---\n"}, `no image named "nope"`)
	wantErr(t, map[string]string{"pages/a.md": "---\ntitle: A\ntemplate: info\nhero: {src: /static/img/missing.png, alt: x}\n---\n"},
		"hero.src", "no such file")
	wantErr(t, map[string]string{"pages/a.md": "---\ntitle: A\ntemplate: info\n---\nSee {{studio_url}}\n"}, "unknown setting {{studio_url}}")

	// The environment overrides hns_url.
	b, err := Load(Source{
		Files:  tree(map[string]string{"pages/a.md": "---\ntitle: A\ntemplate: info\n---\n[x]({{hns_url}})\n"}),
		Getenv: func(k string) string { return map[string]string{"HNS_URL": "https://hns.live"}[k] },
	})
	if err != nil {
		t.Fatal(err)
	}
	if b.Site.HNSURL != "https://hns.live" || !strings.Contains(b.Pages[0].BodyHTML, `href="https://hns.live"`) {
		t.Errorf("HNS_URL not applied: %q / %q", b.Site.HNSURL, b.Pages[0].BodyHTML)
	}
}

func TestArenaLinks(t *testing.T) {
	b, err := Load(Source{
		Files: tree(map[string]string{"pages/arena.md": `---
title: Arena
template: game
game:
  year: Now
  trailer: {label: Watch MLC trailer, url: "{{arena_url}}/league#trailer"}
links:
  - {label: Arena, url: "{{arena_url}}"}
---
[League]({{arena_url}}/league) [Maps]({{arena_url}}/#maps)
`}),
		Getenv: func(k string) string { return map[string]string{"ARENA_URL": "https://arena.test/"}[k] },
	})
	if err != nil {
		t.Fatal(err)
	}
	p := b.Pages[0]
	if p.Game.Trailer == nil || p.Game.Trailer.URL != "https://arena.test/league#trailer" {
		t.Fatalf("unexpected Arena trailer: %v", p.Game.Trailer)
	}
	if p.Links[0].URL != "https://arena.test" || !strings.Contains(p.BodyHTML, `href="https://arena.test/league"`) || !strings.Contains(p.BodyHTML, `href="https://arena.test/#maps"`) {
		t.Fatalf("unexpected Arena links: %v %s", p.Links, p.BodyHTML)
	}
}

func buildRepo(t *testing.T, b *Bundle, drafts bool) *Repo {
	t.Helper()
	path := filepath.Join(t.TempDir(), "content.db")
	if err := Build(path, b); err != nil {
		t.Fatal(err)
	}
	r, err := OpenRepo(path, drafts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	return r
}

func TestDraftFiltering(t *testing.T) {
	b := mustLoad(t, map[string]string{
		"pages/live.md":            "---\ntitle: Live\ntemplate: info\nnav: true\nnav_order: 40\n---\n",
		"pages/wip.md":             "---\ntitle: WIP\ntemplate: info\nnav: true\nnav_order: 10\ndraft: true\n---\n",
		"posts/2026-01-01-old.md":  "---\ntitle: Old\ntags: [Site]\n---\n",
		"posts/2026-02-01-next.md": "---\ntitle: Next\ntags: [Site]\ndraft: true\n---\n",
	})
	for _, drafts := range []bool{false, true} {
		r := buildRepo(t, b, drafts)
		posts, err := r.Posts()
		if err != nil {
			t.Fatal(err)
		}
		tagged, _ := r.PostsTagged("Site")
		_, wipOK, _ := r.Page("wip")
		_, nextOK, _ := r.Post("next")
		site, _ := r.Site()
		nav, _ := r.Nav(site)
		want := 1
		if drafts {
			want = 2
		}
		if len(posts) != want || len(tagged) != want || wipOK != drafts || nextOK != drafts || len(nav) != want+1 {
			t.Errorf("drafts=%v: posts %d tagged %d wip %v next %v nav %d", drafts, len(posts), len(tagged), wipOK, nextOK, len(nav))
		}
		if drafts && (posts[0].Slug != "next" || nav[0].Label != "WIP") {
			t.Errorf("order: first post %s, first nav %s", posts[0].Slug, nav[0].Label)
		}
	}
}

func TestGameOrder(t *testing.T) {
	game := func(year string, current bool) string {
		c := "false"
		if current {
			c = "true"
		}
		return "---\ntitle: G\ntemplate: game\ngame: {year: '" + year + "', current: " + c + "}\n---\n"
	}
	r := buildRepo(t, mustLoad(t, map[string]string{
		"pages/old.md": game("2010", false), "pages/now.md": game("Now", true), "pages/mid.md": game("2015", false),
	}), false)
	games, _ := r.Games()
	history, _ := r.HistoryGames()
	current, _ := r.CurrentGames()
	var got []string
	for _, g := range games {
		got = append(got, g.Slug)
	}
	if strings.Join(got, ",") != "now,mid,old" || len(history) != 2 || len(current) != 1 {
		t.Errorf("games %v, history %d, current %d", got, len(history), len(current))
	}
}

func TestSkeletonsLoad(t *testing.T) {
	if got := Slugify("Placeholder: Doomworld's  CTF 2015!"); got != "placeholder-doomworlds-ctf-2015" {
		t.Errorf("Slugify = %q", got)
	}
	files := map[string]string{"posts/2026-01-01-a-post.md": string(PostSkeleton("A post: with colon"))}
	for _, tpl := range Templates {
		files["pages/new-"+tpl+".md"] = string(PageSkeleton("New "+tpl, tpl))
	}
	b := mustLoad(t, files)
	for _, p := range b.Pages {
		if !p.Draft {
			t.Errorf("%s skeleton is not a draft", p.Slug)
		}
	}
	if b.Posts[0].Title != "A post: with colon" || !b.Posts[0].Draft {
		t.Errorf("post skeleton = %+v", b.Posts[0])
	}
}

// TestSiteContent loads the real content/ tree, so `go test` catches broken content too.
func TestSiteContent(t *testing.T) {
	b, err := Load(Source{Files: os.DirFS("../../content"), Static: os.DirFS("../../static")})
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Pages) == 0 || len(b.Posts) == 0 {
		t.Fatalf("content tree is empty: %s", b.Summary())
	}
	for _, p := range b.Posts {
		if strings.HasPrefix(p.Title, "Placeholder") && !p.Placeholder {
			t.Errorf("%s: placeholder post not flagged placeholder: true", p.Slug)
		}
	}
}

func TestPublicNames(t *testing.T) {
	for _, sep := range []string{"", " ", "-", "_", "."} {
		_, err := load(t, map[string]string{
			"data/site.yaml":           siteYAML + "description: GHOUL" + sep + "slayer and friends\n",
			"posts/2026-01-01-test.md": "---\ntitle: Test\ndraft: true\n---\n**Alex" + sep + "MAX**’s map\n",
		})
		for _, want := range []string{"data/site.yaml: line", "use Al Dente", "posts/2026-01-01-test.md: line 5: use Lexi Mayfield"} {
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("separator %q: expected %q in %v", sep, want, err)
			}
		}
	}
	if _, err := load(t, map[string]string{
		"posts/2026-01-01-test.md": "---\ntitle: Al Dente\n---\nLexi Mayfield and Alex Maxwell",
	}); err != nil {
		t.Fatal(err)
	}
}

// Include text shipped outside the content loader, such as captions, templates
// and the scripts that generate site data.
func TestPublicSourceNames(t *testing.T) {
	root := os.DirFS("../..")
	var l loader
	err := fs.WalkDir(root, ".", func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if file != "." && (strings.HasPrefix(d.Name(), ".") || d.Name() == "vendor" || d.Name() == "node_modules") {
				return fs.SkipDir
			}
			return nil
		}
		var data []byte
		switch filepath.Ext(file) {
		case ".md", ".yaml", ".yml", ".json", ".csv", ".toml", ".xml", ".html", ".templ", ".go", ".css", ".js", ".svg", ".vtt", ".srt", ".txt", ".py":
			data, err = fs.ReadFile(root, file)
			if err != nil {
				return err
			}
		}
		l.checkNames(file, data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, err := range l.errs {
		t.Error(err)
	}
}
