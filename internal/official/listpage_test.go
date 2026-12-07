package official

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// testdata/sachet_list_page.html is the live SACHET list page of 2026-12-07,
// trimmed to three alerts, verbatim. No test here reaches the real host.

const (
	pageGUID0 = "1796624498238028"
	pageGUID1 = "1796546657521014"
	pageGUID2 = "1796546747575011"
)

func TestParseListPageFixture(t *testing.T) {
	body := fixture(t, "sachet_list_page.html")
	items, err := ParseListPage(bytes.NewReader(body))
	if err != nil {
		t.Fatalf("ParseListPage: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("got %d items, want 3", len(items))
	}
	wantGUIDs := []string{pageGUID0, pageGUID1, pageGUID2}
	wantDates := []time.Time{
		time.Date(2026, 12, 7, 6, 25, 47, 0, time.UTC),
		time.Date(2026, 12, 6, 9, 37, 39, 0, time.UTC),
		time.Date(2026, 12, 6, 8, 54, 19, 0, time.UTC),
	}
	for i, it := range items {
		if it.GUID != wantGUIDs[i] {
			t.Errorf("item %d GUID = %q, want %q", i, it.GUID, wantGUIDs[i])
		}
		if !it.PubDate.Equal(wantDates[i]) || it.PubDate.Location() != time.UTC {
			t.Errorf("item %d PubDate = %v, want %v UTC", i, it.PubDate, wantDates[i])
		}
		if it.IssuerLabel != "" {
			t.Errorf("item %d IssuerLabel = %q, want empty", i, it.IssuerLabel)
		}
		if it.GUID == "" {
			t.Errorf("item %d has an empty GUID", i)
		}
		if strings.Contains(it.Link, "rss_india.xml") {
			t.Errorf("item %d Link is the header link: %q", i, it.Link)
		}
	}
	const hindi = "अगले 24 घंटों के दौरान गंगानगर और हनुमानगढ़ के कुछ इलाकों में घना कोहरा छाने की संभावना है। आपदा प्रबंधन विभाग जयपुर राजस्थान"
	if !strings.Contains(string(body), ">"+hindi+"</a>") {
		t.Fatal("test constant does not match the fixture")
	}
	if items[0].Title != hindi {
		t.Errorf("item 0 Title = %q", items[0].Title)
	}
	const want1 = "Avalanche with low danger level is likely to occur above 2800 metres over Chamba, Kinnaur, Kullu, Lahul and Spiti in next 24 hours."
	if items[1].Title != want1 {
		t.Errorf("item 1 Title = %q", items[1].Title)
	}
}

func TestFetchListReadsTheHTMLPage(t *testing.T) {
	var mu sync.Mutex
	pageBody, capBody := fixture(t, "sachet_list_page.html"), fixture(t, "cap_cwc_flood.xml")
	var accept string
	var capURIs []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case sachetRSSPath:
			accept = r.Header.Get("Accept")
			w.Header().Set("Content-Type", "text/html;charset=UTF-8")
			_, _ = w.Write(pageBody)
		case sachetCAPPath:
			capURIs = append(capURIs, r.URL.RequestURI())
			serveXML(w, capBody)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := testClient(srv.URL, ClientConfig{})
	res, err := c.FetchList(context.Background(), "", "")
	if err != nil {
		t.Fatalf("FetchList: %v", err)
	}
	if res.NotModified {
		t.Error("NotModified is true")
	}
	want := []string{pageGUID0, pageGUID1, pageGUID2}
	if len(res.Items) != len(want) {
		t.Fatalf("got %d items, want %d", len(res.Items), len(want))
	}
	for i, g := range want {
		if res.Items[i].GUID != g {
			t.Errorf("item %d GUID = %q, want %q", i, res.Items[i].GUID, g)
		}
	}
	mu.Lock()
	gotAccept := accept
	mu.Unlock()
	if !strings.HasPrefix(gotAccept, "application/rss+xml") || !strings.Contains(gotAccept, "text/html") {
		t.Errorf("Accept = %q", gotAccept)
	}

	results := c.FetchCAPs(context.Background(), res.Items[:1])
	if len(results) != 1 {
		t.Fatalf("got %d CAP results, want 1", len(results))
	}
	r0 := results[0]
	if r0.Err != nil {
		t.Fatalf("CAP fetch: %v", r0.Err)
	}
	if !r0.Kept {
		t.Error("CAP not kept")
	}
	if r0.Version.GUID != pageGUID0 {
		t.Errorf("Version.GUID = %q", r0.Version.GUID)
	}
	if r0.Version.IssuerLabel == "" {
		t.Error("Version.IssuerLabel is empty, want the CAP sender fallback")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(capURIs) != 1 || capURIs[0] != "/cap_public_website/FetchXMLFile?identifier="+pageGUID0 {
		t.Errorf("CAP requests = %v", capURIs)
	}
}

func TestListRoot(t *testing.T) {
	cases := []struct {
		name string
		body []byte
		want string
	}{
		{"rss fixture", fixture(t, "rss_head.xml"), "rss"},
		{"page fixture", fixture(t, "sachet_list_page.html"), "html"},
		{"doctype and uppercase html", []byte("<!DOCTYPE html>\n<HTML><BODY></BODY></HTML>"), "html"},
		{"plain text", []byte("this is not xml"), ""},
		{"json", []byte(`{"a":1}`), ""},
		{"empty", nil, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := listRoot(c.body); got != c.want {
				t.Errorf("listRoot = %q, want %q", got, c.want)
			}
		})
	}
}

func TestParseListPageLinks(t *testing.T) {
	const capBase = "https://sachet.ndma.gov.in" + sachetCAPPath
	var b strings.Builder
	b.WriteString("<html><body><div id=\"logo\">\n")
	b.WriteString("<a href=\"https://sachet.ndma.gov.in/cap_public_website/rss/rss_india.xml\">All India feed</a>\n")
	b.WriteString("</div><dl>\n")
	b.WriteString("<dd><a href=\"https://evil.example" + sachetCAPPath + "?identifier=1796000000000001\">Elsewhere</a></dd>\n")
	b.WriteString("<dt><span class=\"comments\">Mon, 07 Dec 2026 01:00:00 GMT</span></dt>\n")
	b.WriteString("<dd><a href=\"https://sachet.ndma.gov.in/cap_public_website/other?identifier=1796000000000001\">Other path</a></dd>\n")
	b.WriteString("<dd><a href=\"javascript:alert(1)\">Script</a></dd>\n")
	b.WriteString("<dd><A HREF='" + capBase + "?identifier=1796000000000002'>Upper case tag</A></dd>\n")
	b.WriteString("<dt><span class=\"comments\">Mon, 07 Dec 2026 02:00:00 GMT</span></dt>\n")
	b.WriteString("<dd><a href=\"" + sachetCAPPath + "?identifier=1796000000000003\">Root relative</a></dd>\n")
	b.WriteString("<dt><span class='comments'>Mon, 07 Dec 2026 03:00:00 GMT</span></dt>\n")
	b.WriteString("<dd><a href=\"" + capBase + "?identifier=1796000000000004&amp;x=1\">A &amp; B&#39;s <b>flood</b>\nwarning</a></dd>\n")
	b.WriteString("<dt><span class=\"comments\">Mon, 07 Dec 2026 04:00:00 GMT</span></dt>\n")
	b.WriteString("<dd><a href=\"" + capBase + "?identifier=abc\">Bad id</a></dd>\n")
	b.WriteString("<dt><span class=\"comments\">Mon, 07 Dec 2026 05:00:00 GMT</span></dt>\n")
	b.WriteString("<dd><a href=\"" + capBase + "?identifier=1796000000000006\">No date here</a></dd>\n")
	b.WriteString("<dd><a href=\"" + capBase + "?identifier=1796000000000007\">Has date</a></dd>\n")
	b.WriteString("<dt><span class=\"comments\">Mon, 07 Dec 2026 07:00:00 GMT</span></dt>\n")
	b.WriteString("</dl></body></html>\n")

	items, err := ParseListPage(strings.NewReader(b.String()))
	if err != nil {
		t.Fatalf("ParseListPage: %v", err)
	}
	wantGUIDs := []string{
		"1796000000000002", "1796000000000003", "1796000000000004",
		"abc", "1796000000000006", "1796000000000007",
	}
	if len(items) != len(wantGUIDs) {
		var got []string
		for _, it := range items {
			got = append(got, it.GUID)
		}
		t.Fatalf("got items %v, want %v", got, wantGUIDs)
	}
	for i, g := range wantGUIDs {
		if items[i].GUID != g {
			t.Errorf("item %d GUID = %q, want %q", i, items[i].GUID, g)
		}
	}
	if got, want := items[2].Title, "A & B's flood warning"; got != want {
		t.Errorf("amp item Title = %q, want %q", got, want)
	}
	if ValidGUID(items[3].GUID) {
		t.Error("the abc item passes ValidGUID")
	}
	hour := func(h int) time.Time { return time.Date(2026, 12, 7, h, 0, 0, 0, time.UTC) }
	wantDates := []time.Time{hour(2), hour(3), hour(4), hour(5), {}, hour(7)}
	for i, d := range wantDates {
		if !items[i].PubDate.Equal(d) {
			t.Errorf("item %d PubDate = %v, want %v", i, items[i].PubDate, d)
		}
	}
	if !items[4].PubDate.IsZero() {
		t.Error("the dateless item took a date")
	}
}

func TestParseListPageItemCap(t *testing.T) {
	if ListMaxItems != 500 {
		t.Fatalf("ListMaxItems = %d, want 500", ListMaxItems)
	}
	var b strings.Builder
	b.WriteString("<html><body><dl>\n")
	for i := 0; i < ListMaxItems+5; i++ {
		b.WriteString("<dd><a href=\"" + sachetCAPPath + "?identifier=" + strconv.Itoa(1000000000000000+i) + "\">Alert</a></dd>\n")
		b.WriteString("<dt><span class=\"comments\">Mon, 07 Dec 2026 06:25:47 GMT</span></dt>\n")
	}
	b.WriteString("</dl></body></html>\n")
	items, err := ParseListPage(strings.NewReader(b.String()))
	if err != nil {
		t.Fatalf("ParseListPage: %v", err)
	}
	if len(items) != ListMaxItems {
		t.Fatalf("got %d items, want %d", len(items), ListMaxItems)
	}
	if items[0].GUID != "1000000000000000" {
		t.Errorf("first GUID = %q", items[0].GUID)
	}
	if want := strconv.Itoa(1000000000000000 + ListMaxItems - 1); items[len(items)-1].GUID != want {
		t.Errorf("last GUID = %q, want %q", items[len(items)-1].GUID, want)
	}
	if items[len(items)-1].PubDate.IsZero() {
		t.Error("the last kept item lost its date")
	}
}

func TestParseListPageRefuses(t *testing.T) {
	cases := []struct {
		name string
		body []byte
	}{
		{"rss body", fixture(t, "rss_head.xml")},
		{"empty body", nil},
		{"oversize page", append([]byte("<html>"), bytes.Repeat([]byte(" "), RSSMaxBytes)...)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			items, err := ParseListPage(bytes.NewReader(c.body))
			if !errors.Is(err, ErrParse) {
				t.Fatalf("err = %v, want ErrParse", err)
			}
			if items != nil {
				t.Errorf("items = %v, want nil", items)
			}
		})
	}
	items, err := ParseListPage(strings.NewReader("<html><body><dl></dl></body></html>"))
	if err != nil || len(items) != 0 {
		t.Errorf("empty list: items %d, err %v", len(items), err)
	}
}

func serveAs(contentType string, body []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		_, _ = w.Write(body)
	}
}

func TestFetchListStillReadsRSS(t *testing.T) {
	body := fixture(t, "rss_head.xml")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { serveXML(w, body) }))
	defer srv.Close()
	res, err := testClient(srv.URL, ClientConfig{}).FetchList(context.Background(), "", "")
	if err != nil {
		t.Fatalf("FetchList: %v", err)
	}
	if len(res.Items) != 5 {
		t.Fatalf("got %d items, want 5", len(res.Items))
	}
	if res.Items[0].GUID != "1792916961451006" || res.Items[0].IssuerLabel != "IMD Thiruvananthapuram" {
		t.Errorf("first item = %+v", res.Items[0])
	}
}

func TestFetchListReadsRSSLabelledHTML(t *testing.T) {
	cases := []struct {
		name, contentType string
		body              []byte
		want              int
	}{
		{"rss labelled text/html", "text/html", fixture(t, "rss_head.xml"), 5},
		{"page labelled text/xml", "text/xml", fixture(t, "sachet_list_page.html"), 3},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(serveAs(c.contentType, c.body))
			defer srv.Close()
			res, err := testClient(srv.URL, ClientConfig{}).FetchList(context.Background(), "", "")
			if err != nil {
				t.Fatalf("FetchList: %v", err)
			}
			if len(res.Items) != c.want {
				t.Errorf("got %d items, want %d", len(res.Items), c.want)
			}
		})
	}
}

func TestFetchListRefusesOtherBodies(t *testing.T) {
	cases := []struct {
		name, contentType, body, secret string
	}{
		{"html without an alert page", "text/html", "Service Unavailable", "Service Unavailable"},
		{"json", "application/json", `{"hidden":"secretvalue"}`, "secretvalue"},
		{"atom feed", "text/xml", `<?xml version="1.0"?><feed><title>secretvalue</title></feed>`, "secretvalue"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(serveAs(c.contentType, []byte(c.body)))
			defer srv.Close()
			_, err := testClient(srv.URL, ClientConfig{}).FetchList(context.Background(), "", "")
			if err == nil {
				t.Fatal("no error")
			}
			if ErrorClass(err) != "parse" {
				t.Errorf("ErrorClass = %q, want parse", ErrorClass(err))
			}
			if !errors.Is(err, ErrParse) {
				t.Errorf("error does not wrap ErrParse: %v", err)
			}
			text := err.Error()
			if strings.Contains(text, srv.URL) || strings.Contains(text, strings.TrimPrefix(srv.URL, "http://")) || strings.Contains(text, c.secret) {
				t.Errorf("error text leaks the url or the body: %q", text)
			}
		})
	}
}
