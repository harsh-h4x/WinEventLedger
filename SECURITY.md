# Security and privacy

WinEventLedger is a local aggregate summary tool for explicitly supplied authorized Event Viewer XML exports. It is not a live collector, forensic acquisition tool, credential tool, incident verdict engine, or full XSD validator.

No external XML resolution, DTD, or custom entity support is enabled. Size, depth, token, record, provider and metadata bounds limit work on supplied inputs. Use ordinary local files in a trusted directory; this is not a sandbox or a defense against all resource exhaustion risks.

Raw event payloads, computer/account metadata, SIDs and raw unknown provider identifiers are not emitted. Known provider labels, event IDs, exact UTC times and aggregate counts may nevertheless be sensitive. Review the report before sharing. A clean or empty report is not proof of security.

For a suspected project vulnerability, prefer private GitHub vulnerability reporting if enabled. Otherwise request private contact from the maintainer without posting sensitive content. Use minimal synthetic inputs and specify the version. Do not test systems without authorization. There is no response-time SLA.
