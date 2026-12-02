# Security

Security rules for this repository. Marked blocks are maintained by Harness remediation. Text outside those blocks is left as written.


<!-- harness-remediation:sec-sql-bind -->
### sec-sql-bind — Bind SQL parameters

Request values such as uid must be passed to DB.Query as bound parameters with ? placeholders, never formatted into the SQL string.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-template-escape -->
### sec-template-escape — Let html/template escape request data

Pass raw request values to html/template and keep markup and script in the template files. Do not wrap request data in template.HTML or build inline JS with fmt.Sprintf.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-zip-slip -->
### sec-zip-slip — Resolve archive entries inside the target directory

When extracting archives, resolve every entry name through safeJoin (Join, Clean, prefix check) and reject entries that escape the target directory.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-env-secrets -->
### sec-env-secrets — Load credentials from the environment

Credentials and credential hashes (GOVWA_DB_PASSWORD, GOVWA_ADMIN_PASSWORD_HASH, GOVWA_USER1_PASSWORD_HASH, GOVWA_CSA_OTP_HASH) come from env vars and checks fail closed when unset. Values committed earlier remain in git history, so rotate them.
<!-- /harness-remediation -->

<!-- harness-remediation:sec-cors-same-origin -->
### sec-cors-same-origin — No wildcard CORS with credentials

JSON responses are same-origin only. If cross-origin access is ever needed, match the request Origin against an explicit allowlist instead of using a wildcard.
<!-- /harness-remediation -->
