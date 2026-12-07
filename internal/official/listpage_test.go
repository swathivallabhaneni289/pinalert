package official

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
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
