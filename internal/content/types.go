// internal/content/types.go
// System: chaoscore-site
// Content types the views render. Loaded from content/ (Markdown + YAML) through the content database.
package content

import "time"

// Page templates: Page.Template picks the layout at /{slug}.
const (
	TemplateGame    = "game"    // hero image, tagline, body, spec sheet, gallery, link buttons
	TemplateArticle = "article" // long-form text
	TemplateInfo    = "info"    // short info/about page with an optional fact list
	TemplateGallery = "gallery" // image grid
)

// Templates lists the valid Page.Template values.
var Templates = []string{TemplateGame, TemplateArticle, TemplateInfo, TemplateGallery}

// Image is a picture under /static/ or /media/. Width and Height are its pixel
// size, so the browser can reserve space before it loads; the loader reads
// them from the file when the content leaves them out. In content files an
// image is either written out or named by its key in data/images.yaml.
type Image struct {
	Src     string `yaml:"src" json:"src"`
	Alt     string `yaml:"alt" json:"alt"`
	Caption string `yaml:"caption" json:"caption,omitempty"`
	Width   int    `yaml:"width" json:"width"`
	Height  int    `yaml:"height" json:"height"`

	ref string // name in data/images.yaml, resolved by the loader
}

// Link is a labelled URL. A URL starting with "/" stays on this site.
type Link struct {
	Label string `yaml:"label" json:"label"`
	URL   string `yaml:"url" json:"url"`
}

// Fact is one label/value pair in a spec sheet or readout.
type Fact struct {
	Label string `yaml:"label" json:"label"`
	Value string `yaml:"value" json:"value"`
}

// Award is a recognition with a citable source.
type Award struct {
	Title  string `yaml:"title" json:"title"` // e.g. "Multiplayer Award"
	Event  string `yaml:"event" json:"event"` // e.g. "Cacowards 2015"
	Source Link   `yaml:"source" json:"source"`
}

// Quote is a short excerpt from a cited source.
type Quote struct {
	Text   string `yaml:"text" json:"text"`
	Author string `yaml:"author" json:"author"`
	Source Link   `yaml:"source" json:"source"`
}

// Stat is a headline number on the history timeline, such as a server's player limit.
type Stat struct {
	Value string `yaml:"value" json:"value"`
	Note  string `yaml:"note" json:"note"`
}

// Game holds the fields only the game template uses (frontmatter `game:`).
type Game struct {
	Kind    string `yaml:"kind" json:"kind"`       // what it is, e.g. "Doom multiplayer mod"
	Year    string `yaml:"year" json:"year"`       // release year, or "Now" while in development
	Status  string `yaml:"status" json:"status"`   // e.g. "In development", "Released"
	Current bool   `yaml:"current" json:"current"` // in development now: shown under "Now transmitting", not in History
	Facts   []Fact `yaml:"facts" json:"facts"`     // spec sheet
	Trailer *Link  `yaml:"trailer" json:"trailer,omitempty"`
	Award   *Award `yaml:"award" json:"award,omitempty"`
	Quote   *Quote `yaml:"quote" json:"quote,omitempty"`
	Plan    Image  `yaml:"plan" json:"plan"`           // optional top-down map plan, drawn as a blueprint
	Stat    *Stat  `yaml:"stat" json:"stat,omitempty"` // optional timeline highlight
}

// Page is a page at /{slug}, from content/pages/{slug}.md. Game pages
// (Template "game") are the projects.
type Page struct {
	Slug      string  `json:"slug"`
	Title     string  `json:"title"`
	Template  string  `json:"template"` // one of the Template* constants
	Tagline   string  `json:"tagline"`  // one line under the title
	Summary   string  `json:"summary"`  // plain text: cards, meta description, lede
	Hero      Image   `json:"hero"`
	BodyHTML  string  `json:"-"` // rendered Markdown body; trusted (author-written)
	Gallery   []Image `json:"gallery"`
	Links     []Link  `json:"links"`
	ShowInNav bool    `json:"nav"`
	NavOrder  int     `json:"nav_order"`
	NavTitle  string  `json:"nav_title"` // optional shorter nav label
	Draft     bool    `json:"draft"`
	Game      *Game   `json:"game,omitempty"` // set for Template "game"
}

// NavLabel is the page's label in the nav.
func (p Page) NavLabel() string {
	if p.NavTitle != "" {
		return p.NavTitle
	}
	return p.Title
}

// Post is a news post at /news/{slug}, from content/posts/YYYY-MM-DD-{slug}.md.
type Post struct {
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Date        time.Time `json:"date"`
	Summary     string    `json:"summary"`
	Cover       Image     `json:"cover"`
	Tags        []string  `json:"tags"`
	BodyHTML    string    `json:"-"` // rendered Markdown body; trusted (author-written)
	Draft       bool      `json:"draft"`
	Placeholder bool      `json:"placeholder"` // sample content, labelled as such on the page
}

// NavItem is one header link.
type NavItem struct {
	Label string `yaml:"label" json:"label"`
	Href  string `yaml:"href" json:"href"`
	Order int    `yaml:"order" json:"order"`
}

// Home is the text of the home page (content/data/home.yaml).
type Home struct {
	Eyebrow       string `yaml:"eyebrow" json:"eyebrow"`
	Title         string `yaml:"title" json:"title"` // the wordmark's alt text
	LedeHTML      string `yaml:"lede" json:"lede"`   // may contain <strong>
	Actions       []Link `yaml:"actions" json:"actions"`
	Readouts      []Fact `yaml:"readouts" json:"readouts"`
	NowKicker     string `yaml:"now_kicker" json:"now_kicker"`
	NowTitle      string `yaml:"now_title" json:"now_title"`
	HistoryKicker string `yaml:"history_kicker" json:"history_kicker"`
	HistoryTitle  string `yaml:"history_title" json:"history_title"`
	HistoryLede   string `yaml:"history_lede" json:"history_lede"`
	NewsKicker    string `yaml:"news_kicker" json:"news_kicker"`
	NewsTitle     string `yaml:"news_title" json:"news_title"`
}

// Heading is the title band of an index page (/projects, /news).
type Heading struct {
	Number      string `yaml:"number" json:"number"` // small code before the kicker, e.g. "00"
	Kicker      string `yaml:"kicker" json:"kicker"`
	Title       string `yaml:"title" json:"title"`
	Lede        string `yaml:"lede" json:"lede"`
	Description string `yaml:"description" json:"description"` // meta description
}

// NotFound is the text of the 404 page.
type NotFound struct {
	Kicker      string `yaml:"kicker" json:"kicker"`
	Title       string `yaml:"title" json:"title"`
	Text        string `yaml:"text" json:"text"`
	Button      string `yaml:"button" json:"button"`
	Description string `yaml:"description" json:"description"`
}

// Site holds site-wide settings (content/data/site.yaml) and the home page text.
type Site struct {
	Name              string    `yaml:"name" json:"name"`
	Tagline           string    `yaml:"tagline" json:"tagline"`
	Description       string    `yaml:"description" json:"description"`
	ArenaURL          string    `yaml:"arena_url" json:"arena_url"`
	HNSURL            string    `yaml:"hns_url" json:"hns_url"` // the Hide and Seek site; {{hns_url}} in content; HNS_URL overrides
	Nav               []NavItem `yaml:"nav" json:"nav"`         // fixed entries; pages with nav: true are added
	FooterNoteHTML    string    `yaml:"footer_note" json:"footer_note"`
	Projects          Heading   `yaml:"projects" json:"projects"`
	News              Heading   `yaml:"news" json:"news"`
	NotFound          NotFound  `yaml:"not_found" json:"not_found"`
	PlaceholderNotice string    `yaml:"placeholder_notice" json:"placeholder_notice"` // HTML, shown on placeholder posts
	Home              Home      `yaml:"-" json:"home"`                                // from data/home.yaml
}
