// Package wineventledger summarizes explicitly supplied Windows Event XML exports
// offline. It returns counts, a UTC time range, and privacy-conscious provider
// labels, without returning event payloads, accounts, or computer identifiers.
package wineventledger

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	// MaxInputBytes is the maximum raw XML input size.
	MaxInputBytes = 8 << 20
	// MaxEvents bounds the number of events in an export.
	MaxEvents = 10000
	// MaxProviders bounds the number of distinct provider groups in an export.
	MaxProviders     = 512
	maxDepth         = 64
	maxTokens        = 500000
	maxAttrs         = 128
	maxProviderBytes = 256
	eventNS          = "http://schemas.microsoft.com/win/2004/08/events/event"
)

// EventIDCount counts the EventID element's decimal value. Legacy Qualifiers
// are intentionally not combined with EventID.
type EventIDCount struct {
	EventID uint16 `json:"event_id"`
	Count   int    `json:"count"`
}

// ProviderCount counts events and event IDs within a provider group.
// Common Windows provider labels are fixed allowlist entries; all other
// provider labels are private, export-local aliases.
type ProviderCount struct {
	Label    string         `json:"label"`
	Count    int            `json:"count"`
	EventIDs []EventIDCount `json:"event_ids"`
}

// Report contains aggregate results only. Timestamps are the earliest and
// latest supplied SystemTime values converted to UTC. Empty exports have no
// time range. A report is not proof of event authenticity or investigation.
type Report struct {
	Events    int             `json:"events"`
	FirstUTC  string          `json:"first_utc,omitempty"`
	LastUTC   string          `json:"last_utc,omitempty"`
	EventIDs  []EventIDCount  `json:"event_ids"`
	Providers []ProviderCount `json:"providers"`
}

var knownProviders = map[string]bool{
	"Microsoft-Windows-Eventlog":              true,
	"Microsoft-Windows-Security-Auditing":     true,
	"Microsoft-Windows-Kernel-General":        true,
	"Microsoft-Windows-Kernel-Power":          true,
	"Microsoft-Windows-WindowsUpdateClient":   true,
	"Microsoft-Windows-Time-Service":          true,
	"Microsoft-Windows-DNS-Client":            true,
	"Microsoft-Windows-GroupPolicy":           true,
	"Microsoft-Windows-TaskScheduler":         true,
	"Microsoft-Windows-DistributedCOM":        true,
	"Microsoft-Windows-NetworkProfile":        true,
	"Microsoft-Windows-User Profiles Service": true,
	"Service Control Manager":                 true,
	"EventLog":                                true,
	"Application Error":                       true,
	"Windows Error Reporting":                 true,
	"MsiInstaller":                            true,
	"Disk":                                    true,
	"Ntfs":                                    true,
	"volmgr":                                  true,
}

type currentEvent struct {
	providerKey, publicLabel               string
	hasProvider, hasID, hasTime, hasSystem bool
	id                                     uint16
	stamp                                  time.Time
}
type group struct {
	label string
	count int
	ids   map[uint16]int
}
type accum struct {
	totals      map[uint16]int
	groups      map[string]*group
	count       int
	first, last time.Time
}

func newAccum() *accum { return &accum{totals: map[uint16]int{}, groups: map[string]*group{}} }
func (a *accum) add(e *currentEvent) error {
	if !e.hasSystem || !e.hasProvider || !e.hasID || !e.hasTime {
		return errors.New("event is missing required System metadata")
	}
	g, exists := a.groups[e.providerKey]
	if !exists {
		if len(a.groups) >= MaxProviders {
			return errors.New("provider group limit exceeded")
		}
		g = &group{label: e.publicLabel, ids: map[uint16]int{}}
		a.groups[e.providerKey] = g
	}
	if a.count >= MaxEvents {
		return errors.New("event limit exceeded")
	}
	a.count++
	a.totals[e.id]++
	g.count++
	g.ids[e.id]++
	if a.count == 1 || e.stamp.Before(a.first) {
		a.first = e.stamp
	}
	if a.count == 1 || e.stamp.After(a.last) {
		a.last = e.stamp
	}
	return nil
}

func idsReport(ids map[uint16]int) []EventIDCount {
	keys := make([]int, 0, len(ids))
	for k := range ids {
		keys = append(keys, int(k))
	}
	sort.Ints(keys)
	output := make([]EventIDCount, 0, len(keys))
	for _, k := range keys {
		output = append(output, EventIDCount{uint16(k), ids[uint16(k)]})
	}
	return output
}
func (a *accum) report() Report {
	r := Report{Events: a.count, EventIDs: idsReport(a.totals), Providers: []ProviderCount{}}
	if a.count > 0 {
		r.FirstUTC = a.first.UTC().Format(time.RFC3339Nano)
		r.LastUTC = a.last.UTC().Format(time.RFC3339Nano)
	}
	keys := make([]string, 0, len(a.groups))
	for k := range a.groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	alias := 0
	for _, k := range keys {
		g := a.groups[k]
		label := g.label
		if label == "" {
			alias++
			label = fmt.Sprintf("redacted-provider-%03d", alias)
		}
		r.Providers = append(r.Providers, ProviderCount{label, g.count, idsReport(g.ids)})
	}
	sort.Slice(r.Providers, func(i, j int) bool { return r.Providers[i].Label < r.Providers[j].Label })
	return r
}

// decodeInput bounds raw bytes and decodes UTF-8 (optional BOM) or UTF-16
// (required little- or big-endian BOM). Invalid sequences are rejected.
func decodeInput(reader io.Reader) ([]byte, string, error) {
	if reader == nil {
		return nil, "", errors.New("XML reader is nil")
	}
	b, err := io.ReadAll(io.LimitReader(reader, MaxInputBytes+1))
	if err != nil {
		return nil, "", errors.New("XML input read failed")
	}
	if len(b) > MaxInputBytes {
		return nil, "", errors.New("XML input exceeds 8 MiB")
	}
	var order binary.ByteOrder
	kind := "utf-8"
	if bytes.HasPrefix(b, []byte{0xff, 0xfe}) {
		order = binary.LittleEndian
		kind = "utf-16le"
	} else if bytes.HasPrefix(b, []byte{0xfe, 0xff}) {
		order = binary.BigEndian
		kind = "utf-16be"
	}
	if order != nil {
		b = b[2:]
		if len(b)%2 != 0 {
			return nil, "", errors.New("invalid UTF-16 XML")
		}
		var out strings.Builder
		out.Grow(len(b))
		for i := 0; i < len(b); i += 2 {
			u := rune(order.Uint16(b[i : i+2]))
			if u >= 0xd800 && u <= 0xdbff {
				if i+4 > len(b) {
					return nil, "", errors.New("invalid UTF-16 XML")
				}
				v := rune(order.Uint16(b[i+2 : i+4]))
				if v < 0xdc00 || v > 0xdfff {
					return nil, "", errors.New("invalid UTF-16 XML")
				}
				out.WriteRune(utf16.DecodeRune(u, v))
				i += 2
			} else if u >= 0xdc00 && u <= 0xdfff {
				return nil, "", errors.New("invalid UTF-16 XML")
			} else {
				out.WriteRune(u)
			}
		}
		return []byte(out.String()), kind, nil
	}
	b = bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf})
	if !utf8.Valid(b) {
		return nil, "", errors.New("invalid UTF-8 XML")
	}
	return b, kind, nil
}

var encodingAttr = regexp.MustCompile(`(?i)\bencoding\s*=\s*(?:"([^"]*)"|'([^']*)')`)
var timestampShape = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,9})?(Z|[+-][0-9]{2}:[0-9]{2})$`)

func encodingMatches(kind, label string) bool {
	label = strings.ToLower(label)
	if kind == "utf-8" {
		return label == "utf-8"
	}
	return label == "utf-16" || label == kind
}
func native(n xml.Name, local string) bool { return n.Space == eventNS && n.Local == local }
func attr(attrs []xml.Attr, name string) string {
	for _, a := range attrs {
		if a.Name.Space == "" && a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}
func checkAttrs(attrs []xml.Attr) error {
	if len(attrs) > maxAttrs {
		return errors.New("XML attribute limit exceeded")
	}
	seen := map[xml.Name]bool{}
	for _, a := range attrs {
		if seen[a.Name] {
			return errors.New("duplicate XML attribute")
		}
		seen[a.Name] = true
	}
	return nil
}
func provider(e *currentEvent, t xml.StartElement) error {
	if e.hasProvider {
		return errors.New("duplicate Provider field")
	}
	label := attr(t.Attr, "Name")
	if label == "" {
		label = attr(t.Attr, "EventSourceName")
	}
	guid := attr(t.Attr, "Guid")
	if len(label) > maxProviderBytes || len(guid) > maxProviderBytes {
		return errors.New("provider field exceeds size limit")
	}
	if strings.TrimSpace(label) != "" {
		e.providerKey = "label:" + label
		if knownProviders[label] {
			e.publicLabel = label
		}
	} else if strings.TrimSpace(guid) != "" {
		e.providerKey = "guid:" + strings.ToLower(guid)
	} else {
		return errors.New("Provider has no usable identifier")
	}
	e.hasProvider = true
	return nil
}
func stamp(e *currentEvent, t xml.StartElement) error {
	if e.hasTime {
		return errors.New("duplicate TimeCreated field")
	}
	value := attr(t.Attr, "SystemTime")
	if !timestampShape.MatchString(value) {
		return errors.New("invalid or missing SystemTime")
	}
	if !strings.HasSuffix(value, "Z") {
		suffix := value[len(value)-5:]
		h, _ := strconv.Atoi(suffix[:2])
		m, _ := strconv.Atoi(suffix[3:])
		if h > 23 || m > 59 {
			return errors.New("invalid SystemTime UTC offset")
		}
	}
	ts, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return errors.New("invalid SystemTime")
	}
	// Formatting times outside this calendar range would produce an output
	// outside the accepted RFC3339 representation.
	if ts.UTC().Year() < 1 || ts.UTC().Year() > 9999 {
		return errors.New("SystemTime outside supported UTC year range")
	}
	e.stamp = ts.UTC()
	e.hasTime = true
	return nil
}
func eventID(e *currentEvent, text string) error {
	v := strings.TrimSpace(text)
	if v == "" || len(v) > 5 {
		return errors.New("invalid EventID")
	}
	for _, r := range v {
		if r < '0' || r > '9' {
			return errors.New("invalid EventID")
		}
	}
	n, err := strconv.ParseUint(v, 10, 16)
	if err != nil {
		return errors.New("invalid EventID")
	}
	e.id = uint16(n)
	e.hasID = true
	return nil
}

// Summarize parses one explicitly supplied XML document, containing either a
// Microsoft Event root or an Events wrapper of direct Event children. It
// validates a documented System-metadata subset, not the full Windows XSD.
// DTDs, non-declaration processing instructions, external resolution, malformed
// XML, structural limits, incomplete records and wrong event namespaces fail
// closed. Errors do not contain excerpts, paths, or raw XML data.
func Summarize(reader io.Reader) (Report, error) {
	data, kind, err := decodeInput(reader)
	if err != nil {
		return Report{}, err
	}
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Strict = true
	// Decoding was done above. Only a declaration matching that verified
	// encoding can reuse the UTF-8 reader; nothing is loaded externally.
	d.CharsetReader = func(label string, input io.Reader) (io.Reader, error) {
		if encodingMatches(kind, label) {
			return input, nil
		}
		return nil, errors.New("unsupported XML encoding")
	}
	a := newAccum()
	var stack []xml.Name
	rootSeen, rootClosed, wrapped, declaration := false, false, false, false
	var e *currentEvent
	eventDepth, systemDepth, fieldDepth := 0, 0, 0
	field, idText := "", ""
	tokens := 0
	for {
		token, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return Report{}, errors.New("malformed or unsupported XML")
		}
		tokens++
		if tokens > maxTokens {
			return Report{}, errors.New("XML token limit exceeded")
		}
		switch t := token.(type) {
		case xml.Directive:
			return Report{}, errors.New("XML directives and DTDs are not accepted")
		case xml.ProcInst:
			if t.Target != "xml" || rootSeen || declaration {
				return Report{}, errors.New("unexpected XML processing instruction")
			}
			declaration = true
			if match := encodingAttr.FindSubmatch(t.Inst); match != nil {
				label := string(match[1])
				if label == "" {
					label = string(match[2])
				}
				if !encodingMatches(kind, label) {
					return Report{}, errors.New("XML encoding declaration does not match input")
				}
			}
		case xml.StartElement:
			depth := len(stack) + 1
			if depth > maxDepth {
				return Report{}, errors.New("XML nesting limit exceeded")
			}
			if err := checkAttrs(t.Attr); err != nil {
				return Report{}, err
			}
			if fieldDepth != 0 {
				return Report{}, errors.New("unexpected nested XML in System metadata")
			}
			stack = append(stack, t.Name)
			if depth == 1 {
				if rootSeen || rootClosed {
					return Report{}, errors.New("multiple XML roots")
				}
				rootSeen = true
				if native(t.Name, "Event") {
					e = &currentEvent{}
					eventDepth = 1
				} else if t.Name.Local == "Events" && (t.Name.Space == "" || t.Name.Space == eventNS) {
					wrapped = true
				} else {
					return Report{}, errors.New("unsupported XML root")
				}
				continue
			}
			if wrapped && depth == 2 {
				if !native(t.Name, "Event") {
					return Report{}, errors.New("Events wrapper contains a non-Event child")
				}
				if a.count >= MaxEvents {
					return Report{}, errors.New("event limit exceeded")
				}
				e = &currentEvent{}
				eventDepth = depth
				continue
			}
			if e == nil {
				return Report{}, errors.New("unexpected XML element")
			}
			if depth == eventDepth+1 {
				if t.Name.Space != eventNS {
					return Report{}, errors.New("unexpected Event child namespace")
				}
				switch t.Name.Local {
				case "System":
					if e.hasSystem {
						return Report{}, errors.New("duplicate System element")
					}
					e.hasSystem = true
					systemDepth = depth
				case "EventData", "UserData", "DebugData", "BinaryEventData", "ProcessingErrorData", "RenderingInfo":
					// Deliberately do not parse or return payload details.
				default:
					return Report{}, errors.New("unsupported Event child")
				}
			} else if systemDepth != 0 && depth == systemDepth+1 {
				switch t.Name.Local {
				case "Provider", "EventID", "TimeCreated":
					if t.Name.Space != eventNS {
						return Report{}, errors.New("unexpected System metadata namespace")
					}
					field = t.Name.Local
					fieldDepth = depth
					switch field {
					case "Provider":
						if err := provider(e, t); err != nil {
							return Report{}, err
						}
					case "TimeCreated":
						if err := stamp(e, t); err != nil {
							return Report{}, err
						}
					case "EventID":
						if e.hasID {
							return Report{}, errors.New("duplicate EventID field")
						}
						idText = ""
					}
				}
			}
		case xml.CharData:
			depth := len(stack)
			if fieldDepth != 0 {
				if field == "EventID" {
					if len(idText)+len(t) > 32 {
						return Report{}, errors.New("EventID text exceeds size limit")
					}
					idText += string(t)
				} else if len(bytes.TrimSpace(t)) != 0 {
					return Report{}, errors.New("unexpected System metadata text")
				}
			} else if (depth == 0 || depth == eventDepth || (wrapped && depth == 1) || depth == systemDepth) && len(bytes.TrimSpace(t)) != 0 {
				return Report{}, errors.New("unexpected XML structural text")
			}
		case xml.EndElement:
			depth := len(stack)
			if depth == 0 {
				return Report{}, errors.New("malformed XML ending")
			}
			if depth == fieldDepth {
				if field == "EventID" {
					if err := eventID(e, idText); err != nil {
						return Report{}, err
					}
				}
				fieldDepth = 0
				field = ""
				idText = ""
			}
			if depth == systemDepth {
				systemDepth = 0
			}
			if depth == eventDepth {
				if err := a.add(e); err != nil {
					return Report{}, err
				}
				e = nil
				eventDepth = 0
			}
			if depth == 1 {
				rootClosed = true
			}
			stack = stack[:depth-1]
		}
	}
	if !rootSeen || !rootClosed || len(stack) != 0 || e != nil {
		return Report{}, errors.New("incomplete XML export")
	}
	return a.report(), nil
}
