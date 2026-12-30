// views/helpers.go
// System: chaoscore-site
// Small Go helpers for the templ views: URLs, dates, numbers, neighbours.
package views

import (
	"strconv"
	"time"

	"github.com/a-h/templ"

	"chaoscore-site/internal/content"
)

func itoa(n int) string { return strconv.Itoa(n) }

// pageURL is where a page is served.
func pageURL(p content.Page) templ.SafeURL { return templ.SafeURL("/" + p.Slug) }

// postURL is where a post is served.
func postURL(p content.Post) templ.SafeURL { return templ.SafeURL("/news/" + p.Slug) }

func isoDate(t time.Time) string  { return t.Format("2006-01-02") }
func longDate(t time.Time) string { return t.Format("2 January 2006") }

// neighbours returns the pages before and after p in list, or nil at either end.
func neighbours(p content.Page, list []content.Page) (prev, next *content.Page) {
	for i := range list {
		if list[i].Slug != p.Slug {
			continue
		}
		if i > 0 {
			prev = &list[i-1]
		}
		if i+1 < len(list) {
			next = &list[i+1]
		}
		break
	}
	return prev, next
}
