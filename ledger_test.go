package wineventledger

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"unicode/utf16"
)

func event(label, id, stamp, tail string) string {
	return fmt.Sprintf(`<Event xmlns="%s"><System><Provider Name="%s"/><EventID>%s</EventID><TimeCreated SystemTime="%s"/></System>%s</Event>`, eventNS, label, id, stamp, tail)
}
func read(t *testing.T, s string) Report {
	t.Helper()
	r, e := Summarize(strings.NewReader(s))
	if e != nil {
		t.Fatal(e)
	}
	return r
}

const T0 = "2026-01-01T00:00:00Z"

func TestSyntheticPrivacy(t *testing.T) {
	b, e := os.ReadFile("examples/synthetic-export.xml")
	if e != nil {
		t.Fatal(e)
	}
	r := read(t, string(b))
	if r.Events != 3 || r.FirstUTC != "2026-01-01T09:00:00.1234567Z" || r.LastUTC != "2026-01-01T10:30:00Z" {
		t.Fatalf("%+v", r)
	}
	if len(r.EventIDs) != 2 || r.EventIDs[0] != (EventIDCount{12, 2}) || r.EventIDs[1] != (EventIDCount{42, 1}) {
		t.Fatalf("%+v", r)
	}
	if len(r.Providers) != 2 || r.Providers[0].Label != "Microsoft-Windows-Kernel-General" || r.Providers[1].Label != "redacted-provider-001" {
		t.Fatalf("%+v", r)
	}
	out, _ := json.Marshal(r)
	for _, private := range []string{"SYNTHETIC-HOST", "NEVER-PRINT", "SYNTHETIC-ACCOUNT", "Synthetic Custom Provider", "Demo message", "Never displayed"} {
		if strings.Contains(string(out), private) {
			t.Fatalf("report emitted private information")
		}
	}
}
func TestAliasesAndChronology(t *testing.T) {
	a := event("private-provider@example.invalid", "42", "2026-01-01T02:00:00+02:00", "")
	b := event("private-provider@example.invalid", "9", "2025-12-31T23:00:00Z", "")
	c := event("another-custom", "42", "2026-01-01T01:00:00Z", "")
	r := read(t, "<Events>"+a+b+c+"</Events>")
	s := read(t, "<Events>"+c+b+a+"</Events>")
	rb, _ := json.Marshal(r)
	sb, _ := json.Marshal(s)
	if string(rb) != string(sb) {
		t.Fatal("report is input-order dependent")
	}
	if r.FirstUTC != "2025-12-31T23:00:00Z" || r.LastUTC != "2026-01-01T01:00:00Z" {
		t.Fatal(r)
	}
	if !strings.Contains(string(rb), "redacted-provider-002") || strings.Contains(string(rb), "@example.invalid") {
		t.Fatal("aliases not private")
	}
	if r.EventIDs[0] != (EventIDCount{9, 1}) || r.EventIDs[1] != (EventIDCount{42, 2}) {
		t.Fatal(r)
	}
}
func TestEmptyAndSingle(t *testing.T) {
	r := read(t, "<Events/>")
	if r.Events != 0 || r.FirstUTC != "" || r.LastUTC != "" || r.EventIDs == nil || r.Providers == nil {
		t.Fatal(r)
	}
	r = read(t, event("EventLog", "0", T0, ""))
	if r.Events != 1 || r.Providers[0].Label != "EventLog" {
		t.Fatal(r)
	}
}
func TestRejectMalformed(t *testing.T) {
	valid := event("EventLog", "1", T0, "")
	cases := []string{
		"", "<Event>no namespace</Event>", "<Unknown/>", "<Events><Wrong/></Events>",
		valid + valid, strings.TrimSuffix(valid, "</Event>"), "<Events>" + valid + "tail</Events>",
		"<!DOCTYPE Events [<!ENTITY hidden SYSTEM 'file:///fictional-placeholder'>]><Events/>",
		"<?unexpected test?><Events/>", "<Events><?unexpected test?></Events>",
		strings.Replace(valid, "<System>", "<System><Provider Name=\"duplicate\"/>", 1),
		strings.Replace(valid, "<System>", "<System><EventID>1</EventID>", 1),
		strings.Replace(valid, "<System>", "<System><TimeCreated SystemTime=\"2026-01-01T00:00:00Z\"/>", 1),
		strings.Replace(valid, "<Provider Name=\"EventLog\"/>", "<Provider Name=\"private\" Name=\"also-private\"/>", 1),
		strings.Replace(valid, "<EventID>1</EventID>", "<EventID xmlns=\"urn:wrong\">1</EventID>", 1),
		strings.Replace(valid, "<EventID>1</EventID>", "<EventID><Number>1</Number></EventID>", 1),
		strings.Replace(valid, "<Provider Name=\"EventLog\"/>", "<Provider Name=\"EventLog\">private-text</Provider>", 1),
		strings.Replace(valid, "<EventID>1</EventID>", "", 1),
		strings.Replace(valid, "</System>", "</System><System/>", 1),
		event("EventLog", "65536", T0, ""),
		event("EventLog", "-1", T0, ""),
		event("EventLog", "1", "2026-02-30T00:00:00Z", ""),
		event("EventLog", "1", "2026-01-01T00:00:00", ""),
		event("EventLog", "1", "2026-01-01T00:00:00+24:00", ""),
		event("EventLog", "1", "2026-01-01T00:00:00.1234567890Z", ""),
		event("EventLog", "1", T0, `<EventData>&unknown;</EventData>`),
		event("EventLog", "1", T0, `<UnknownData/>`),
		"<?xml version=\"1.0\" encoding=\"UTF-16\"?><Events/>",
		string([]byte{0xff}),
	}
	for i, input := range cases {
		r, err := Summarize(strings.NewReader(input))
		if err == nil {
			t.Fatalf("invalid test %d accepted %+v", i, r)
		}
		if r.Events != 0 || strings.Contains(err.Error(), "private-text") || strings.Contains(err.Error(), "also-private") {
			t.Fatal("failure leaked content or partial report")
		}
	}
	if _, err := Summarize(nil); err == nil {
		t.Fatal("nil reader accepted")
	}
}
func encode16(s string, order binary.ByteOrder, bom []byte) []byte {
	b := append([]byte{}, bom...)
	for _, u := range utf16.Encode([]rune(s)) {
		var pair [2]byte
		order.PutUint16(pair[:], u)
		b = append(b, pair[:]...)
	}
	return b
}
func TestUnicode(t *testing.T) {
	for _, item := range []struct {
		order binary.ByteOrder
		bom   []byte
	}{
		{binary.LittleEndian, []byte{0xff, 0xfe}}, {binary.BigEndian, []byte{0xfe, 0xff}},
	} {
		s := `<?xml version="1.0" encoding="UTF-16"?>` + event("Custom-示例", "1", T0, `<EventData>😀</EventData>`)
		r, e := Summarize(strings.NewReader(string(encode16(s, item.order, item.bom))))
		if e != nil || r.Events != 1 {
			t.Fatalf("UTF16 rejected: %v", e)
		}
		mismatch := `<?xml version="1.0" encoding="utf-8"?><Events/>`
		if _, e := Summarize(strings.NewReader(string(encode16(mismatch, item.order, item.bom)))); e == nil {
			t.Fatal("inconsistent declaration accepted")
		}
	}
	if r := read(t, "\ufeff"+event("EventLog", "1", T0, "")); r.Events != 1 {
		t.Fatal(r)
	}
	for _, bad := range [][]byte{{0xff, 0xfe, 0x00}, {0xff, 0xfe, 0x00, 0xd8}, {0xfe, 0xff, 0xdc, 0x00}} {
		if _, err := Summarize(strings.NewReader(string(bad))); err == nil {
			t.Fatal("bad UTF16 accepted")
		}
	}
}
func TestPayloadFieldsIgnored(t *testing.T) {
	r := read(t, event("EventLog", "7", T0, `<EventData><System><Provider Name="Custom secret"/><EventID>999</EventID><TimeCreated SystemTime="2021-01-01T00:00:00Z"/></System></EventData>`))
	if r.Events != 1 || r.EventIDs[0].EventID != 7 || r.FirstUTC != T0 || len(r.Providers) != 1 {
		t.Fatal(r)
	}
}
func TestLimits(t *testing.T) {
	for _, input := range []string{
		strings.Repeat(" ", MaxInputBytes+1),
		event(strings.Repeat("a", maxProviderBytes+1), "1", T0, ""),
		event("EventLog", "1", T0, `<EventData>`+strings.Repeat("<X>", maxDepth)+strings.Repeat("</X>", maxDepth)+`</EventData>`),
		"<Events>" + strings.Repeat(event("EventLog", "1", T0, ""), MaxEvents+1) + "</Events>",
	} {
		if _, err := Summarize(strings.NewReader(input)); err == nil {
			t.Fatal("limit not enforced")
		}
	}
	var many strings.Builder
	many.WriteString("<Events>")
	for i := 0; i <= MaxProviders; i++ {
		many.WriteString(event(fmt.Sprintf("Custom-%d", i), "1", T0, ""))
	}
	many.WriteString("</Events>")
	if _, err := Summarize(strings.NewReader(many.String())); err == nil {
		t.Fatal("provider group limit not enforced")
	}
	var attrs strings.Builder
	for i := 0; i <= maxAttrs; i++ {
		fmt.Fprintf(&attrs, " a%d=\"x\"", i)
	}
	if _, err := Summarize(strings.NewReader("<Events" + attrs.String() + "/>")); err == nil {
		t.Fatal("attribute limit not enforced")
	}
}
func TestTokenLimit(t *testing.T) {
	input := event("EventLog", "1", T0, `<EventData>`+strings.Repeat("<X/>", maxTokens/2)+`</EventData>`)
	if _, err := Summarize(strings.NewReader(input)); err == nil {
		t.Fatal("token bound not enforced")
	}
}
func FuzzSummarize(f *testing.F) {
	f.Add(event("EventLog", "1", T0, ""))
	f.Add("<Events/>")
	f.Add("<!DOCTYPE Events><Events/>")
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 4096 {
			return
		}
		r, e := Summarize(strings.NewReader(s))
		if e != nil {
			return
		}
		total := 0
		for _, x := range r.EventIDs {
			total += x.Count
		}
		if total != r.Events {
			t.Fatal("event total mismatch")
		}
		total = 0
		for _, g := range r.Providers {
			total += g.Count
		}
		if total != r.Events {
			t.Fatal("provider total mismatch")
		}
	})
}
