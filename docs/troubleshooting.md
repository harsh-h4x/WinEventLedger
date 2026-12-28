# Troubleshooting

## First checks

- Confirm you are using the latest version and note your operating system.
- Check that the input is a Windows Event Viewer XML export and that the file is complete.
- Try a small export first to separate file problems from tool problems.

## The file will not parse

Open the export in a text editor and check that it is not truncated and that the XML tags are closed. Note the exact error message and the line it points to.

## The summary looks empty or incomplete

Check the time range and channels included in the export, and confirm the events you expect are present in the XML.

## Still stuck

Open an issue with your version, the command you ran, and the exact error. WinEventLedger works offline, so do not upload sensitive event logs. Share a small redacted sample instead.
