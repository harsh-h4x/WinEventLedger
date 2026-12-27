# Sharing a summary safely

WinEventLedger summarises Windows Event Viewer XML exports offline with privacy in mind. Even a summary can contain details you should review before posting it in an issue or chat.

## Review before sharing

- Look for computer names, user names, domain names, and IP addresses.
- Remove file paths that reveal a home directory or internal share.
- Check event messages for tokens, passwords, licence keys, and customer data.
- Keep timestamps only when they help explain the problem, and consider rounding them.
- Share the smallest export that still reproduces the issue.

## Make a useful report

Include the WinEventLedger version or commit, the command or library call used, the Windows version, and what you expected the summary to show. If you edited the export for privacy, say which fields were changed so a maintainer does not chase a redaction artefact.

## Keep the original private

Store the raw XML export locally. Post the reviewed summary, not the raw export, unless a maintainer asks for a private channel.
