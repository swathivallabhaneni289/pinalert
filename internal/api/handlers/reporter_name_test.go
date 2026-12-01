package handlers

// reporter_name_test.go pins the reporter_name key on the wire (quick
// 261201-juk): it rides beside reporter_profile_path and is omitted when empty.

import (
	"encoding/json"
	"strings"
	"testing"

	"pinalert/internal/service"
)

func TestReporterNameOnTheWire(t *testing.T) {
	b, err := json.Marshal(reportViewToResponse(service.ReportView{ReporterProfilePath: "/u/ravi.k", ReporterName: "Ravi Kumar"}))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"reporter_name":"Ravi Kumar"`) {
		t.Errorf("body %s lacks reporter_name", b)
	}
	b, err = json.Marshal(reportViewToResponse(service.ReportView{}))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), `"reporter_name"`) {
		t.Errorf("zero view body %s carries reporter_name, want it omitted", b)
	}
}
