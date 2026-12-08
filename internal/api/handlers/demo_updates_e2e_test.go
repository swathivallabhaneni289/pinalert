// demo_updates_e2e_test.go proves the Demo's practice bell over the real router
// and a real Postgres (quick 261208-wsz plan 03, 2026-12-09, owner: "yes build
// both"): a fresh visit's bell is empty; once the practice report and the
// pretend neighbours reach the real threshold the bell holds one unread row
// worded exactly as the real reached_live row (Now confirmed, the report's first
// line, the trust sentence); read, remove and Clear all work in memory with the
// real validation messages; a row about an ended report leaves; the Updates
// screen and the hub draw the same rows with Demo addresses only; and the four
// routes write nothing and set no cookie.
package handlers_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"pinalert/internal/demo"
	"pinalert/internal/service"
)

// demoBellWire is the answer of GET /updates, as the bell script reads it.
type demoBellWire struct {
	Unread  int `json:"unread"`
	Updates []struct {
		ID         int64     `json:"id"`
		Kind       string    `json:"kind"`
		ReportID   *int64    `json:"report_id"`
		Available  bool      `json:"available"`
		Unread     bool      `json:"unread"`
		Event      string    `json:"event"`
		ReportLine string    `json:"report_line"`
		Category   string    `json:"category"`
		Severity   string    `json:"severity"`
		Trust      string    `json:"trust"`
		Label      string    `json:"label"`
		CreatedAt  time.Time `json:"created_at"`
	} `json:"updates"`
}

// bell reads the Demo bell and requires 200.
func (d *demoE2E) bell() demoBellWire {
	d.t.Helper()
	status, raw := d.do(http.MethodGet, "/updates", nil)
	if status != http.StatusOK {
		d.t.Fatalf("GET Demo updates = %d, want 200: %s", status, raw)
	}
	var out demoBellWire
	if err := json.Unmarshal(raw, &out); err != nil {
		d.t.Fatalf("decoding the Demo bell %s: %v", raw, err)
	}
	return out
}

// fieldError decodes the real error shape.
func demoFieldError(t *testing.T, raw []byte) (field, message string) {
	t.Helper()
	var e struct {
		Error struct {
			Field   string `json:"field"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &e); err != nil {
		t.Fatalf("decoding the error %s: %v", raw, err)
	}
	return e.Error.Field, e.Error.Message
}

// advanceTouching moves the world clock by total in steps shorter than the
// Demo's idle limit, reading the bell between them, as a visitor who stays on
// the page does (an idle world is dropped).
func (d *demoE2E) advanceTouching(total time.Duration) {
	d.t.Helper()
	for step := 20 * time.Minute; total > 0; total -= step {
		if total < step {
			step = total
		}
		d.clock.Advance(step)
		d.bell()
	}
}

// confirmPractice posts a practice report and moves the clock until the
// neighbours confirm it.
func (d *demoE2E) confirmPractice() int64 {
	d.t.Helper()
	id := d.postPracticeMedium()
	d.clock.Advance(time.Duration(service.IndependentAgreementThreshold)*demo.NeighbourInterval + 2*time.Second)
	return id
}

func TestDemoBellFreshVisitIsEmpty(t *testing.T) {
	d := newDemoE2E(t)
	resp, err := d.client.Get(d.srv.URL + "/demo/api/v/" + d.visit + "/updates")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET Demo updates = %d, want 200", resp.StatusCode)
	}
	if got := resp.Header.Get("Cache-Control"); !strings.Contains(got, "no-store") {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	if got := resp.Header.Values("Set-Cookie"); len(got) != 0 {
		t.Errorf("the bell set a cookie: %v", got)
	}
	var out demoBellWire
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.Unread != 0 || out.Updates == nil || len(out.Updates) != 0 {
		t.Errorf("a fresh visit's bell = %+v, want unread 0 and an empty list (not null)", out)
	}
	// The seeded record reports make no row, even after a late read.
	d.advanceTouching(20 * time.Minute)
	if b := d.bell(); b.Unread != 0 || len(b.Updates) != 0 {
		t.Errorf("twenty minutes later the bell = %+v", b)
	}
}

func TestDemoBellRowAfterTheNeighboursConfirm(t *testing.T) {
	d := newDemoE2E(t)
	id := d.postPracticeMedium()
	// One neighbour has voted: the real bell has no row for that.
	d.clock.Advance(demo.NeighbourInterval + time.Second)
	if b := d.bell(); len(b.Updates) != 0 || b.Unread != 0 {
		t.Fatalf("after one confirmation the bell = %+v, want no row", b)
	}
	d.clock.Advance(demo.NeighbourInterval)
	b := d.bell()
	if b.Unread != 1 || len(b.Updates) != 1 {
		t.Fatalf("after the threshold the bell = %+v, want one unread row", b)
	}
	row := b.Updates[0]

	// The words are the real row's, from the same service functions.
	items, _ := d.feed()
	mine := itemByID(items, id)
	trust, _ := mine["trust"].(map[string]any)
	if row.Kind != string(service.UpdateReachedLive) || !row.Available || !row.Unread ||
		row.ReportID == nil || *row.ReportID != id {
		t.Errorf("the row = %+v", row)
	}
	if row.Event != service.EventLine(service.UpdateReachedLive) {
		t.Errorf("event = %q, want %q", row.Event, service.EventLine(service.UpdateReachedLive))
	}
	if want, _ := trust["confirmed_sentence"].(string); want == "" || row.Trust != want {
		t.Errorf("trust = %q, want the report's confirmed sentence %q", row.Trust, want)
	}
	if row.ReportLine != "Water over the road near the school" {
		t.Errorf("report line = %q", row.ReportLine)
	}
	if row.Category != "Flood" || row.Severity != "Medium" {
		t.Errorf("category and severity = %q %q", row.Category, row.Severity)
	}
	if !strings.HasPrefix(row.Label, "New. Now confirmed. ") {
		t.Errorf("label = %q", row.Label)
	}

	// Later reads add no second row.
	d.clock.Advance(30 * time.Second)
	if b2 := d.bell(); len(b2.Updates) != 1 || b2.Updates[0].ID != row.ID {
		t.Errorf("a later read gave %+v", b2)
	}

	// Read: the real field errors, then the real mark.
	status, raw := d.do(http.MethodPost, "/updates/read", map[string]any{"up_to": 0})
	if field, msg := demoFieldError(t, raw); status != http.StatusBadRequest || field != "up_to" || msg != service.UpToMessage {
		t.Errorf("read with up_to 0 = %d %q %q", status, field, msg)
	}
	status, raw = d.do(http.MethodPost, "/updates/read", map[string]any{"up_to": 1, "extra": true})
	if field, _ := demoFieldError(t, raw); status != http.StatusBadRequest || field != "body" {
		t.Errorf("read with an unknown field = %d %q", status, field)
	}
	if status, _ = d.do(http.MethodPost, "/updates/read", map[string]any{"up_to": row.ID}); status != http.StatusNoContent {
		t.Fatalf("read = %d, want 204", status)
	}
	if b3 := d.bell(); b3.Unread != 0 || len(b3.Updates) != 1 || b3.Updates[0].Unread {
		t.Errorf("after read the bell = %+v", b3)
	}

	// Dismiss: the real field errors, then the real removal.
	status, raw = d.do(http.MethodPost, "/updates/dismiss", map[string]any{"created_at": row.CreatedAt})
	if field, msg := demoFieldError(t, raw); status != http.StatusBadRequest || field != "id" || msg != service.RemoveIDMessage {
		t.Errorf("dismiss with no id = %d %q %q", status, field, msg)
	}
	status, raw = d.do(http.MethodPost, "/updates/dismiss", map[string]any{"id": row.ID})
	if field, msg := demoFieldError(t, raw); status != http.StatusBadRequest || field != "created_at" || msg != service.ShownAtMessage {
		t.Errorf("dismiss with no created_at = %d %q %q", status, field, msg)
	}
	if status, _ = d.do(http.MethodPost, "/updates/dismiss", map[string]any{"id": row.ID + 40, "created_at": row.CreatedAt}); status != http.StatusNoContent {
		t.Errorf("dismiss of an unknown id = %d, want 204", status)
	}
	if len(d.bell().Updates) != 1 {
		t.Errorf("an unknown id changed the list")
	}
	if status, _ = d.do(http.MethodPost, "/updates/dismiss", map[string]any{"id": row.ID, "created_at": row.CreatedAt}); status != http.StatusNoContent {
		t.Fatalf("dismiss = %d, want 204", status)
	}
	if b4 := d.bell(); len(b4.Updates) != 0 {
		t.Errorf("after dismiss the bell = %+v", b4)
	}

	// Clear all: a second practice report gets its own row, and Clear removes it.
	d.confirmPractice()
	b5 := d.bell()
	if len(b5.Updates) != 1 || b5.Updates[0].ID == row.ID {
		t.Fatalf("the second report's bell = %+v", b5)
	}
	status, raw = d.do(http.MethodPost, "/updates/clear", map[string]any{"up_to": 0, "created_at": b5.Updates[0].CreatedAt})
	if field, msg := demoFieldError(t, raw); status != http.StatusBadRequest || field != "up_to" || msg != service.UpToMessage {
		t.Errorf("clear with up_to 0 = %d %q %q", status, field, msg)
	}
	status, raw = d.do(http.MethodPost, "/updates/clear", map[string]any{"up_to": b5.Updates[0].ID})
	if field, msg := demoFieldError(t, raw); status != http.StatusBadRequest || field != "created_at" || msg != service.ShownAtMessage {
		t.Errorf("clear with no created_at = %d %q %q", status, field, msg)
	}
	if status, _ = d.do(http.MethodPost, "/updates/clear", map[string]any{"up_to": b5.Updates[0].ID, "created_at": b5.Updates[0].CreatedAt}); status != http.StatusNoContent {
		t.Fatalf("clear = %d, want 204", status)
	}
	if b6 := d.bell(); len(b6.Updates) != 0 || b6.Unread != 0 {
		t.Errorf("after clear the bell = %+v", b6)
	}
}

func TestDemoBellRowLeavesWhenTheReportEnds(t *testing.T) {
	d := newDemoE2E(t)
	d.confirmPractice()
	if len(d.bell().Updates) != 1 {
		t.Fatal("setup: no row")
	}
	d.advanceTouching(9 * time.Hour)
	if b := d.bell(); len(b.Updates) != 0 || b.Unread != 0 {
		t.Errorf("an ended report's row stayed: %+v", b)
	}
}

func TestDemoBellRoutesAnswerAsTheOtherDemoRoutesDo(t *testing.T) {
	d := newDemoE2E(t)
	for _, visit := range []string{"short", "AAAAAAAAAAAAAAAAAAAAAA", "../x"} {
		for _, call := range []struct{ method, path string }{
			{http.MethodGet, "/updates"}, {http.MethodPost, "/updates/read"},
			{http.MethodPost, "/updates/dismiss"}, {http.MethodPost, "/updates/clear"},
		} {
			req, err := http.NewRequest(call.method, d.srv.URL+"/demo/api/v/"+visit+call.path, strings.NewReader(`{}`))
			if err != nil {
				t.Fatal(err)
			}
			resp, err := d.client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusNotFound {
				t.Errorf("%s %s with visit %q = %d, want 404", call.method, call.path, visit, resp.StatusCode)
			}
		}
	}
}

// TestDemoBellRowsOnThePages: after the neighbours confirm, the Updates screen
// and the hub draw the one row with the real words and a Demo address, the
// bell's trigger carries the Demo report prefix and a row opens only under /demo.
func TestDemoBellRowsOnThePages(t *testing.T) {
	d := newDemoE2E(t)
	id := d.confirmPractice()
	get := func(path string) (*http.Response, string) {
		t.Helper()
		return demoPageGet(t, d.client, d.srv.URL+path)
	}

	// The list: five hub rows, Updates first with the new tag.
	list := "/demo/activity?v=" + d.visit
	resp, body := get(list)
	demoNewPageChecks(t, list, d.visit, resp, body)
	demoLinksCarryFrom(t, list, body, false)
	if keys := demoHubKeysOf(body); !reflect.DeepEqual(keys, []string{"updates", "confirmed", "disputed", "resolved", "ended"}) {
		t.Errorf("the hub rows are %v", keys)
	}
	if !strings.Contains(body, `class="activity-hub__new">1 new</span>`) {
		t.Errorf("the Updates hub row lacks its red 1 new tag")
	}
	if strings.Contains(body, `id="updates-rows"`) {
		t.Errorf("the list draws the Updates rows, which belong to the Updates screen alone")
	}
	if want := `href="/demo/activity?v=` + d.visit + `&amp;part=updates&amp;back=list"`; !strings.Contains(body, want) {
		t.Errorf("the Updates hub row does not open the Demo Updates screen with back=list: want %s", want)
	}

	// The Updates screen.
	screen := "/demo/activity?part=updates&v=" + d.visit
	resp, body = get(screen)
	demoNewPageChecks(t, screen, d.visit, resp, body)
	demoLinksCarryFrom(t, screen, body, false)
	for _, want := range []string{
		`<title>Pinalert Demo: Updates</title>`, `<h1 class="app-topbar__title">Updates</h1>`, `data-part="updates"`,
		`id="updates-rows"`, `id="updates-clear"`, `class="urow urow--new"`, `data-unread="true"`,
		`<span class="urow__event">Now confirmed</span>`,
		`<span class="urow__line">Water over the road near the school</span>`,
		`Flood`, `Medium`, `class="urow__remove"`,
		`class="urow__link" href="/demo?v=` + d.visit + `&amp;report=` + strconv.FormatInt(id, 10) + `"`,
		// The phone back arrow of the bell's own address goes to Demo Nearby.
		`class="app-topbar__back" href="/demo?v=` + d.visit + `"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("GET %s lacks %s", screen, want)
		}
	}
	items, _ := d.feed()
	trust, _ := itemByID(items, id)["trust"].(map[string]any)
	if sentence, _ := trust["confirmed_sentence"].(string); !strings.Contains(body, `<span class="urow__trust">`+sentence+`</span>`) {
		t.Errorf("GET %s lacks the trust sentence %q", screen, sentence)
	}
	if strings.Contains(body, `class="activity-hub"`) {
		t.Errorf("the Updates screen draws the hub")
	}
	if n := len(demoPartsOf(body)); n != 1 {
		t.Errorf("the Updates screen draws %d parts, want 1", n)
	}

	// Reached from the list, the back arrow goes to the list.
	from := "/demo/activity?part=updates&back=list&v=" + d.visit
	if _, body = get(from); !strings.Contains(body, `class="app-topbar__back" href="/demo/activity?v=`+d.visit+`"`) {
		t.Errorf("the Updates screen opened from the list does not go back to the list")
	}

	// Removing the row in memory leaves the screen empty, with the real words.
	if status, _ := d.do(http.MethodPost, "/updates/clear", map[string]any{"up_to": d.bell().Updates[0].ID, "created_at": d.bell().Updates[0].CreatedAt}); status != http.StatusNoContent {
		t.Fatalf("clear = %d", status)
	}
	if _, body = get(screen); strings.Contains(body, `id="updates-rows"`) || !strings.Contains(body, "No updates yet") ||
		!strings.Contains(body, "Changes on reports you posted or voted on will show here.") {
		t.Errorf("an empty Updates screen does not show the real empty state")
	}

	// A fresh visit has the same pages, empty.
	fresh := newDemoE2E(t)
	_, body = demoPageGet(t, fresh.client, fresh.srv.URL+"/demo/activity?v="+fresh.visit)
	if strings.Contains(body, "activity-hub__new") || !strings.Contains(body, `data-part-link="updates"`) {
		t.Errorf("a fresh visit's list should show the Updates row with no new tag")
	}
}
