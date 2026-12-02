# Security

Security rules for this repository. Marked blocks are maintained by Harness remediation. Text outside those blocks is left as written.


<!-- harness-remediation:sec-sql-bind -->
### sec-sql-bind — Bind SQL parameters

Request values such as uid go to the database through placeholders (`DB.Query` with `?`), never through `fmt.Sprintf`.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-template-autoescape -->
### sec-template-autoescape — Let html/template escape request data

Pass request data to templates as plain strings and keep markup and `<script>` variables in the template files. Never cast request data to `template.HTML` or build script text in Go.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-zip-extract -->
### sec-zip-extract — Contain archive extraction paths

Extract archives entry by entry through `extractSafe`/`safeJoin`, which rejects absolute names and any path that escapes the destination.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-env-credentials -->
### sec-env-credentials — Keep credentials out of source

Database, seed-user and lab OTP credentials come from `GOVWA_*` environment variables read through `config.RequiredEnv` and fail closed when unset. Document new variables in README.md and rotate values that were committed earlier.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-no-wildcard-cors -->
### sec-no-wildcard-cors — No wildcard CORS on JSON responses

`RenderAsJson` sets no CORS headers, so the same-origin policy applies. If cross-origin access is ever needed, reflect only an env-configured allowlisted Origin and send `Vary: Origin`.
<!-- /harness-remediation -->
