# Report contract

## Accepted document shape

WinEventLedger accepts the Windows Event XML metadata subset identified by Microsoft's [Event schema](https://learn.microsoft.com/en-us/windows/win32/wes/eventschema-schema). It accepts one namespaced `Event` or a single `Events` wrapper (empty namespace or standard Event namespace) containing namespaced `Event` children directly. The namespace must be exactly the Microsoft Event namespace. No network lookup is performed for namespace strings.

A required direct `System` element provides:

| Field | Meaning |
| --- | --- |
| Provider Name | Preferred grouping key, never printed unless an exact fixed public-name allowlist match |
| EventSourceName | Legacy provider fallback when Name is absent |
| Guid | Private grouping fallback if no usable provider label was supplied |
| EventID | Decimal value of the exported EventID element, 0–65535 |
| TimeCreated SystemTime | Timestamp with explicit timezone, converted to UTC |

A provider value can be invented by the source XML. Group counts do not authenticate the provider or assert an event actually occurred. EventID values may have different meanings in different providers; legacy `Qualifiers` are not interpreted or combined. The timestamp reflects only what the supplied file states, not collection time or a verified clock.

Ignored payload subtrees are read only as required to reject malformed XML and meet parser limits. They are not decoded into event messages, account identities, computer names or unrequested values.

## JSON format

```json
{
  "events": 1,
  "first_utc": "2026-01-01T09:00:00Z",
  "last_utc": "2026-01-01T09:00:00Z",
  "event_ids": [{"event_id": 12, "count": 1}],
  "providers": [
    {
      "label": "Microsoft-Windows-Kernel-General",
      "count": 1,
      "event_ids": [{"event_id": 12, "count": 1}]
    }
  ]
}
```

This is a synthetic, illustrative form. The aggregate report does not return individual event records. Top-level event IDs and each provider's ID counts are sorted numerically. Provider labels are sorted lexicographically. Unknown provider identities are grouped privately and assigned deterministic numbered aliases from a sorted set of identifiers; aliases are only meaningful inside that export. Adding a provider to an export may shift its aliases.

The IDs, counts, provider grouping, and UTC time range still convey information about a system. Sharing an aggregate report should be limited to an authorized purpose. The input itself is not altered.

## Errors and limits

The tool stops on malformed XML, a directive/DTD, unexpected processing instruction, unsupported or multiple roots, wrong namespace, duplicate required metadata fields, duplicate attributes, missing or invalid metadata, or configured bounds. It reads a maximum 8 MiB raw document and does not resolve external resources. A BOM is mandatory for UTF-16 and its declaration must agree with its encoding. Timestamp precision must be at most 9 fractional digits; a UTC offset must be explicit.

A failed conversion never means that an export contains no events. Check the error and get a well-formed authorized XML export rather than treating an incomplete result as evidence. An empty `Events` wrapper is a valid zero-count result.
