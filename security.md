# Security

Security rules for this repository. Marked blocks are maintained by Harness remediation. Text outside those blocks is left as written.


<!-- harness-remediation:sec-sql-bind -->
### sec-sql-bind — Bind SQL parameters

Request values must reach SQL as bound parameters, as SafeQueryGetData already does, never formatted into the query string.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-template-encoding -->
### sec-template-encoding — Let html/template encode request data

Pass request-derived values to templates as plain strings and keep markup and inline scripts in the template files so html/template applies HTML and JS encoding. Never wrap request data in template.HTML.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-zip-extract -->
### sec-zip-extract — Validate archive entry paths

Untrusted archives must be extracted through a helper that rejects any entry whose resolved path leaves the destination root (zip-slip).
<!-- /harness-remediation -->

<!-- harness-remediation:sec-env-secrets -->
### sec-env-secrets — Keep credentials out of the repository

Database passwords, seeded user credentials and the CSA OTP are loaded from GOVWA_* environment variables, and seeding and OTP verification fail closed when they are unset. Do not commit credentials or credential hashes; rotate any value that was already committed.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-cors-allowlist -->
### sec-cors-allowlist — No wildcard CORS with credentials

JSON responses rely on the browser same-origin policy. If cross-origin access is needed, echo only origins from an explicit allowlist and never combine a wildcard origin with credentials.
<!-- /harness-remediation -->
