// internal/content/index.go
// System: chaoscore-site
// The content database: schema, the rebuild from a loaded Bundle, and the queries the pages use.
package content

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"

	"chaoscore-site/internal/store"
)

// Migrations is the content database schema. The content database is derived
// (rebuilt from content/ at every start), so this list may also be edited
// freely; it still runs through store's migrations like every database.
var Migrations = []store.Migration{{
	Name: "content index",
	SQL: `
CREATE TABLE settings (
	name TEXT PRIMARY KEY,              -- 'site' (data/site.yaml + data/home.yaml)
	data TEXT NOT NULL                  -- JSON of the Go struct
);
CREATE TABLE pages (
	slug      TEXT PRIMARY KEY,
	title     TEXT NOT NULL,
	template  TEXT NOT NULL,
	summary   TEXT NOT NULL,
	nav       INTEGER NOT NULL,         -- 1: listed in the header nav
	nav_order INTEGER NOT NULL,
	nav_title TEXT NOT NULL,
	draft     INTEGER NOT NULL,
	body_html TEXT NOT NULL,
	data      TEXT NOT NULL             -- JSON of the whole Page (hero, gallery, links, game)
);
CREATE INDEX pages_nav ON pages (nav, nav_order);
CREATE TABLE games (
	slug    TEXT PRIMARY KEY REFERENCES pages (slug) ON DELETE CASCADE,
	kind    TEXT NOT NULL,
	year    TEXT NOT NULL,
	status  TEXT NOT NULL,
	current INTEGER NOT NULL            -- 1: in development now
);
CREATE TABLE posts (
	slug        TEXT PRIMARY KEY,
	title       TEXT NOT NULL,
	date        TEXT NOT NULL,          -- YYYY-MM-DD
	summary     TEXT NOT NULL,
	draft       INTEGER NOT NULL,
	placeholder INTEGER NOT NULL,
	body_html   TEXT NOT NULL,
	data        TEXT NOT NULL           -- JSON of the whole Post (cover, tags)
);
CREATE INDEX posts_date ON posts (date DESC);
CREATE TABLE post_tags (
	slug     TEXT NOT NULL REFERENCES posts (slug) ON DELETE CASCADE,
	tag      TEXT NOT NULL,
	position INTEGER NOT NULL,
	PRIMARY KEY (slug, tag)
);
CREATE INDEX post_tags_tag ON post_tags (tag);
`,
}}

// Build writes b into a fresh content database at path (atomically replacing any old one).
func Build(path string, b *Bundle) error {
	return store.Rebuild(path, Migrations, func(db *sql.DB) error {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if err := insertAll(tx, b); err != nil {
			return err
		}
		return tx.Commit()
	})
}

func insertAll(tx *sql.Tx, b *Bundle) error {
	site, err := json.Marshal(b.Site)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO settings (name, data) VALUES ('site', ?)`, site); err != nil {
		return err
	}
	for _, p := range b.Pages {
		data, err := json.Marshal(p)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO pages (slug, title, template, summary, nav, nav_order, nav_title, draft, body_html, data)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			p.Slug, p.Title, p.Template, p.Summary, p.ShowInNav, p.NavOrder, p.NavTitle, p.Draft, p.BodyHTML, data); err != nil {
			return fmt.Errorf("page %s: %w", p.Slug, err)
		}
		if g := p.Game; g != nil {
			if _, err := tx.Exec(`INSERT INTO games (slug, kind, year, status, current) VALUES (?, ?, ?, ?, ?)`,
				p.Slug, g.Kind, g.Year, g.Status, g.Current); err != nil {
				return fmt.Errorf("game %s: %w", p.Slug, err)
			}
		}
	}
	for _, p := range b.Posts {
		data, err := json.Marshal(p)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO posts (slug, title, date, summary, draft, placeholder, body_html, data)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			p.Slug, p.Title, p.Date.Format(dateLayout), p.Summary, p.Draft, p.Placeholder, p.BodyHTML, data); err != nil {
			return fmt.Errorf("post %s: %w", p.Slug, err)
		}
		for i, t := range p.Tags {
			if _, err := tx.Exec(`INSERT INTO post_tags (slug, tag, position) VALUES (?, ?, ?)`, p.Slug, t, i); err != nil {
				return fmt.Errorf("post %s tag %q: %w", p.Slug, t, err)
			}
		}
	}
	return nil
}

// Repo answers the pages' questions from the content database. Drafts are
// left out unless ShowDrafts is set.
type Repo struct {
	db     *sql.DB
	drafts bool
}

// OpenRepo opens the content database built by Build.
func OpenRepo(path string, showDrafts bool) (*Repo, error) {
	db, err := store.Open(path, Migrations)
	if err != nil {
		return nil, err
	}
	return &Repo{db: db, drafts: showDrafts}, nil
}

// Close closes the database.
func (r *Repo) Close() error { return r.db.Close() }

// Site returns the site settings and home page text.
func (r *Repo) Site() (Site, error) {
	var data []byte
	var s Site
	if err := r.db.QueryRow(`SELECT data FROM settings WHERE name = 'site'`).Scan(&data); err != nil {
		return s, fmt.Errorf("content: site settings: %w", err)
	}
	return s, json.Unmarshal(data, &s)
}

// Nav returns the site's fixed nav entries plus every page with nav: true,
// ordered by order (then label).
func (r *Repo) Nav(s Site) ([]NavItem, error) {
	items := append([]NavItem(nil), s.Nav...)
	rows, err := r.db.Query(`SELECT slug, title, nav_title, nav_order FROM pages WHERE nav = 1 AND (draft = 0 OR ?)`, r.drafts)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p Page
		if err := rows.Scan(&p.Slug, &p.Title, &p.NavTitle, &p.NavOrder); err != nil {
			return nil, err
		}
		items = append(items, NavItem{Label: p.NavLabel(), Href: "/" + p.Slug, Order: p.NavOrder})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Order != items[j].Order {
			return items[i].Order < items[j].Order
		}
		return items[i].Label < items[j].Label
	})
	return items, rows.Err()
}

const pageCols = `p.body_html, p.data`

func scanPages(rows *sql.Rows, err error) ([]Page, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Page
	for rows.Next() {
		var body string
		var data []byte
		if err := rows.Scan(&body, &data); err != nil {
			return nil, err
		}
		var p Page
		if err := json.Unmarshal(data, &p); err != nil {
			return nil, err
		}
		p.BodyHTML = body
		out = append(out, p)
	}
	return out, rows.Err()
}

// Page returns the page at /{slug}.
func (r *Repo) Page(slug string) (Page, bool, error) {
	ps, err := scanPages(r.db.Query(`SELECT `+pageCols+` FROM pages p WHERE p.slug = ? AND (p.draft = 0 OR ?)`, slug, r.drafts))
	if err != nil || len(ps) == 0 {
		return Page{}, false, err
	}
	return ps[0], true, nil
}

// games lists game pages: those in development first, then newest first.
func (r *Repo) games(where string) ([]Page, error) {
	return scanPages(r.db.Query(`SELECT `+pageCols+` FROM pages p JOIN games g ON g.slug = p.slug
		WHERE (p.draft = 0 OR ?) `+where+`
		ORDER BY g.current DESC, g.year DESC, p.title, p.slug`, r.drafts))
}

// Games returns every game page (the projects) in display order.
func (r *Repo) Games() ([]Page, error) { return r.games("") }

// CurrentGames returns the games in development now.
func (r *Repo) CurrentGames() ([]Page, error) { return r.games("AND g.current = 1") }

// HistoryGames returns released games, newest first.
func (r *Repo) HistoryGames() ([]Page, error) { return r.games("AND g.current = 0") }

func scanPosts(rows *sql.Rows, err error) ([]Post, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Post
	for rows.Next() {
		var body string
		var data []byte
		if err := rows.Scan(&body, &data); err != nil {
			return nil, err
		}
		var p Post
		if err := json.Unmarshal(data, &p); err != nil {
			return nil, err
		}
		p.BodyHTML = body
		out = append(out, p)
	}
	return out, rows.Err()
}

const postOrder = ` ORDER BY p.date DESC, p.slug`

// Posts returns every post, newest first.
func (r *Repo) Posts() ([]Post, error) {
	return scanPosts(r.db.Query(`SELECT p.body_html, p.data FROM posts p WHERE (p.draft = 0 OR ?)`+postOrder, r.drafts))
}

// LatestPosts returns the n newest posts.
func (r *Repo) LatestPosts(n int) ([]Post, error) {
	return scanPosts(r.db.Query(`SELECT p.body_html, p.data FROM posts p WHERE (p.draft = 0 OR ?)`+postOrder+` LIMIT ?`, r.drafts, n))
}

// PostsTagged returns the posts with the given tag, newest first.
func (r *Repo) PostsTagged(tag string) ([]Post, error) {
	return scanPosts(r.db.Query(`SELECT p.body_html, p.data FROM posts p JOIN post_tags t ON t.slug = p.slug
		WHERE t.tag = ? AND (p.draft = 0 OR ?)`+postOrder, tag, r.drafts))
}

// Post returns the post at /news/{slug}.
func (r *Repo) Post(slug string) (Post, bool, error) {
	ps, err := scanPosts(r.db.Query(`SELECT p.body_html, p.data FROM posts p WHERE p.slug = ? AND (p.draft = 0 OR ?)`, slug, r.drafts))
	if err != nil || len(ps) == 0 {
		return Post{}, false, err
	}
	return ps[0], true, nil
}

// Summary describes a built database, for `import`.
func (b *Bundle) Summary() string {
	var drafts int
	for _, p := range b.Pages {
		if p.Draft {
			drafts++
		}
	}
	for _, p := range b.Posts {
		if p.Draft {
			drafts++
		}
	}
	return fmt.Sprintf("%d pages, %d posts (%d drafts)", len(b.Pages), len(b.Posts), drafts)
}
