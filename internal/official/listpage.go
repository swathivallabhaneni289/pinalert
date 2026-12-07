package official

// The SACHET India list as an HTML page. Since 2026-12-03 the list address
// answers a styled HTML page of about 100 alerts instead of RSS, whatever the
// request asks for. Each alert is a FetchXMLFile link followed by a date. The
// CAP message behind the link is still the alert; only the list changed. This
// file is pure parsing, like rss.go: it makes no request and never logs.

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/url"
	"regexp"
	"strings"
)

// sachetHost is the only host an alert link may name.
const sachetHost = "sachet.ndma.gov.in"

// ListMaxItems is the most alerts read from one list page. The live page holds
// 100; 500 leaves room and bounds the work on a hostile page.
const ListMaxItems = 500

// Go's regexp is RE2, so every scan below runs in time linear in the body (at
// most RSSMaxBytes) and a hostile page cannot make it backtrack.
var (
	// An opening a tag with an href in double or single quotes, then its text up
	// to the closing a tag. Groups: 1 double quoted href, 2 single quoted href,
	// 3 link text. The href must follow whitespace, so data-href never matches.
	anchorPattern = regexp.MustCompile(`(?is)<a(?:\s[^>]*?)?\shref\s*=\s*(?:"([^"]*)"|'([^']*)')[^>]*>(.*?)</a\s*>`)
	// A span whose class is comments, and its text. Group 1 is the text.
	commentsPattern = regexp.MustCompile(`(?is)<span(?:\s[^>]*?)?\sclass\s*=\s*(?:"comments"|'comments')[^>]*>(.*?)</span\s*>`)
	// Any tag, for removing markup from a link text.
	tagPattern = regexp.MustCompile(`(?s)<[^>]*>`)
)

// listRoot returns the lowercased local name of the first start element of the
// body, or "" when the body has none or is not well formed up to it. It never
// reads past that element. An RSS feed gives "rss" and the SACHET page gives
// "html", with or without a doctype line; plain text and JSON give "".
func listRoot(body []byte) string {
	dec := xml.NewDecoder(bytes.NewReader(body))
	for {
		tok, err := dec.Token()
		if err != nil {
			return ""
		}
		if se, ok := tok.(xml.StartElement); ok {
			return strings.ToLower(se.Name.Local)
		}
	}
}

// ParseListPage reads the SACHET India list as the HTML page served since
// 2026-12-03, in page order. An item whose identifier is not a valid id is kept
// as read so FetchCAPs refuses and counts it, as ParseRSS does. Only links to
// the CAP file path on the SACHET host (or root relative) are alerts; the link
// is kept for the record and never requested. The page has no author, so
// IssuerLabel stays empty and ParseCAP names the issuer from the CAP sender.
func ParseListPage(r io.Reader) ([]Item, error) {
	body, err := io.ReadAll(io.LimitReader(r, int64(RSSMaxBytes)+1))
	if err != nil {
		return nil, fmt.Errorf("%w: list page: unreadable body", ErrParse)
	}
	if len(body) > RSSMaxBytes {
		return nil, fmt.Errorf("%w: list page: body too large", ErrParse)
	}
	if listRoot(body) != "html" {
		return nil, fmt.Errorf("%w: list page: not an html page", ErrParse)
	}

	type found struct {
		item       Item
		start, end int
	}
	var alerts []found
	// One more than the cap is collected so the last kept item's date range is
	// still bounded by the start of the next alert link.
	for _, m := range anchorPattern.FindAllSubmatchIndex(body, -1) {
		href := ""
		switch {
		case m[2] >= 0:
			href = string(body[m[2]:m[3]])
		case m[4] >= 0:
			href = string(body[m[4]:m[5]])
		}
		href = html.UnescapeString(href)
		u, err := url.Parse(href)
		if err != nil || u.Path != sachetCAPPath {
			continue
		}
		switch strings.ToLower(u.Scheme) {
		case "", "http", "https":
		default:
			continue
		}
		if u.Host != "" && !strings.EqualFold(u.Host, sachetHost) {
			continue
		}
		text := tagPattern.ReplaceAllString(string(body[m[6]:m[7]]), "")
		text = strings.Join(strings.Fields(html.UnescapeString(text)), " ")
		alerts = append(alerts, found{
			item: Item{
				GUID:  strings.TrimSpace(u.Query().Get("identifier")),
				Title: CleanText(text, HeadlineMaxRunes),
				Link:  CleanText(href, 300),
			},
			start: m[0],
			end:   m[1],
		})
		if len(alerts) > ListMaxItems {
			break
		}
	}

	spans := commentsPattern.FindAllSubmatchIndex(body, -1)
	items := make([]Item, 0, min(len(alerts), ListMaxItems))
	si := 0
	for i, a := range alerts {
		if i >= ListMaxItems {
			break
		}
		limit := len(body)
		if i+1 < len(alerts) {
			limit = alerts[i+1].start
		}
		for si < len(spans) && spans[si][0] < a.end {
			si++
		}
		if si < len(spans) && spans[si][0] < limit {
			text := html.UnescapeString(string(body[spans[si][2]:spans[si][3]]))
			a.item.PubDate = parseRSSDate(text)
		}
		items = append(items, a.item)
	}
	return items, nil
}
