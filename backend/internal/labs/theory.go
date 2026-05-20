package labs

// TheoryArticle is a standalone explainer for a vulnerability class.
// They're readable independently of the labs and serve as background reading.
type TheoryArticle struct {
	Slug    string   `json:"slug"`
	Title   string   `json:"title"`
	Summary string   `json:"summary"`
	Tags    []string `json:"tags"`
	Content string   `json:"content"` // Markdown
}

var Theory = []TheoryArticle{
	{
		Slug:    "injection-101",
		Title:   "Injection 101",
		Summary: "Why mixing user input with code (SQL, shell, LDAP, NoSQL) is the bug that keeps the industry employed.",
		Tags:    []string{"owasp-a03", "sqli", "command-injection"},
		Content: `# Injection 101

Injection happens when an application takes user-supplied data and uses it where the runtime expects **code** — SQL for a database, shell for the OS, JavaScript for a browser, an LDAP filter for a directory. The user controls part of the syntax, not just the data, and can rewrite what the application asks the runtime to do.

## The single underlying cause

> "I concatenated user input into a string that's parsed as code."

Every injection bug has this shape. The fix family is also the same: **don't concatenate** — let the runtime know which parts are data and which are code.

## Three flavors

### SQL injection

The query is built by string concatenation:

` + "```go\n" + `db.Exec("SELECT * FROM users WHERE name = '" + name + "'")` + "\n```\n" + `

An attacker submits ` + "`' OR '1'='1'--`" + ` and the WHERE becomes always-true.

**Fix:** parameterised queries. The driver sends the SQL template and the values separately; the database never parses the values as SQL.

### Command injection

The command line is built by string concatenation:

` + "```go\n" + `exec.Command("sh", "-c", "ping -c 1 " + host).Run()` + "\n```\n" + `

An attacker submits ` + "`1.1.1.1; rm -rf /`" + ` and the shell happily runs both commands.

**Fix:** don't go through ` + "`sh -c`" + `. Pass arguments as a slice (` + "`exec.Command(\"ping\", \"-c\", \"1\", host)`" + `) so no shell parses them. Also validate the input against an allow-list of acceptable shapes.

### Template / template-engine injection

Some template engines evaluate expressions at render time:

` + "```jinja2\n" + `{{ user_input }}   {# fine #}
{{ '7*7' | safe }}   {# 49 #}` + "\n```\n" + `

If the user controls the template string itself, they can run arbitrary code in the rendering process.

**Fix:** never let users supply templates. Render fixed templates with user data as values.

## Detection

- Look for places that build executable strings.
- Audit every ` + "`Exec`/`Query`/`exec.Command`/`eval`/`render`" + ` for direct concatenation.
- Use a SAST tool — taint analysis catches this class.

## Mitigation hierarchy

1. **Parameterise.** Always.
2. **Allow-list.** If you can't parameterise (rare — table/column names, sort orders), accept only known-good values.
3. **Escape.** Last resort, library-grade only — never your own regex.
`,
	},
	{
		Slug:    "xss",
		Title:   "Cross-Site Scripting (reflected · stored · DOM)",
		Summary: "Letting attacker-controlled HTML or JS execute in your users' browsers — and what to do about it.",
		Tags:    []string{"owasp-a03", "xss"},
		Content: `# Cross-Site Scripting

XSS is injection's web-browser sibling. Any time attacker-controlled content reaches a victim's browser in a form the browser will **execute** (parse as HTML, JS, or CSS), you have XSS.

## Three flavors

### Reflected
The payload is echoed back **in the same response** as the request that sent it. Classic vector: ` + "`/search?q=<script>...`" + ` rendered into the page without escaping. Exploitation requires luring the victim to click an attacker-supplied link.

### Stored
The payload is **saved server-side** and rendered for every subsequent viewer. Comments, profile bios, support tickets. Much more dangerous: the attacker doesn't need to interact with each victim — they just visit the page.

### DOM-based
No round-trip — the payload is inserted into the DOM by **client-side JavaScript** that uses ` + "`innerHTML`/`document.write`/`eval`" + ` on attacker-controlled input (often from the URL fragment or postMessage).

## Why escape, not filter

Browsers are lenient parsers. A blocklist that strips ` + "`<script>`" + ` won't catch ` + "`<svg onload>`, `<img src=x onerror>`, `<style>@import url(javascript:...)`, `<iframe srcdoc>`" + `, ` + "`javascript:` URLs in `<a href>`, or `data:` URIs" + `. New bypasses are discovered every year. **Escape on output** so the browser treats your string as text, not markup.

## Defence in depth

1. **Context-aware escaping** at every template boundary (HTML body, attribute, JS, URL).
2. **Content-Security-Policy:** ` + "`script-src 'self'`" + ` blocks injected inline scripts even when escaping fails.
3. ` + "`HttpOnly`" + ` cookies so JS can't steal session tokens. ` + "`Secure`" + ` so they only ride HTTPS. ` + "`SameSite=Lax`" + ` to dampen CSRF.
4. **Trusted Types** (modern browsers): make ` + "`innerHTML`" + ` reject plain strings.
`,
	},
	{
		Slug:    "broken-access",
		Title:   "Broken access control & IDOR",
		Summary: "Authentication asks 'who are you?'. Authorization asks 'are you allowed to do that?'. Most APIs only do the first.",
		Tags:    []string{"owasp-a01", "idor", "bola"},
		Content: `# Broken access control

OWASP A01:2021. The most prevalent serious flaw on the web. Authentication is "we believe you are alice@example.com". **Authorization** is "...therefore you can read order #42 but not order #43". Most apps get the first right and forget the second.

## IDOR (Insecure Direct Object Reference)

The handler uses an identifier from the request without checking it belongs to the current user:

` + "```go\n" + `// BAD
func getOrder(w, r) {
    if !loggedIn(r) { 401 }
    id := r.URL.Query().Get("id")
    return db.QueryRow("SELECT * FROM orders WHERE id = ?", id)
}

// GOOD
return db.QueryRow("SELECT * FROM orders WHERE id = ? AND user_id = ?", id, currentUser.ID)
` + "```\n\n" + `BOLA (Broken Object Level Authorization) is the API-spec name for the same bug.

## Horizontal vs vertical escalation

- **Horizontal:** access resources of another user at the same privilege level (alice reads bob's orders).
- **Vertical:** elevate to a higher privilege (regular user reads admin-only endpoints).

The fix is the same — check authorization on every resource access — but vertical bugs often hide behind "hidden" admin URLs ("security through obscurity") that any logged-in user can simply guess or scrape from a JS bundle.

## Practical patterns

1. **Centralise authorization.** Put it in middleware or a decorator, not scattered through handlers.
2. **Default deny.** Endpoints should require an explicit allow.
3. **Test it.** Every CI run should include "alice tries to read bob's resources and gets 403".
4. UUIDs are not authorization. They make guessing harder; they don't replace checks.
`,
	},
	{
		Slug:    "csrf",
		Title:   "CSRF and SameSite cookies",
		Summary: "Why a cross-site form can do things the user never intended — and how SameSite finally gives us a default-on defence.",
		Tags:    []string{"owasp-a01", "csrf"},
		Content: `# CSRF

Cross-Site Request Forgery exploits the browser's willingness to send your cookies with **any** request to your domain, including requests initiated by other sites.

The attack: a victim is logged into ` + "`bank.example`" + `. They visit ` + "`evil.example`" + `, which contains:

` + "```html\n" + `<form action="https://bank.example/transfer" method="POST">
  <input name="to" value="attacker">
  <input name="amount" value="9999">
</form>
<script>document.forms[0].submit()</script>
` + "```\n\n" + `Browser POSTs to bank.example with the victim's session cookie. Server thinks "logged-in user wants to transfer money." Done.

## Defences

### CSRF tokens
Generate a random, per-session token. Embed it in every form / require it in every state-changing request as a header. The attacker can't read the token (same-origin policy), so they can't include it in their forged request.

### SameSite cookies
The modern primary defence. ` + "`Set-Cookie: ...; SameSite=Lax`" + ` (default in modern browsers) blocks cookies on cross-site **subresource** requests — including form POSTs from other origins. ` + "`Strict`" + ` also blocks top-level navigations.

This single header fixes ~95% of CSRF for free. Combine it with tokens for high-value actions.

### Re-authentication
For password / email changes, require the current password again. The attacker doesn't know it; the form fails.
`,
	},
	{
		Slug:    "ssrf",
		Title:   "SSRF and the metadata endpoint",
		Summary: "When your server is the attacker's HTTP client.",
		Tags:    []string{"owasp-a10", "ssrf"},
		Content: `# Server-Side Request Forgery

The pattern: a feature that takes a URL from the user and fetches it server-side. "Preview this link", "import from URL", "webhook destination", "PDF render from HTML at this address".

The attacker passes a URL the **server** can reach but they cannot — internal services, cloud metadata, localhost admin panels. The server fetches it and either returns the body to the attacker or executes it (e.g. as XML or HTML).

## The cloud-metadata pivot

AWS, GCP, Azure all expose an instance-metadata service at a link-local address (` + "`169.254.169.254`" + `). On AWS that endpoint returns short-lived IAM credentials for the instance's role. SSRF + IMDSv1 = the attacker now signs AWS API calls as your server.

## Defences

1. **Block private and link-local ranges** at the URL fetcher. Don't trust DNS — resolve in user space and check the resolved IP.
2. **Deny by default** — only allow known-good schemes (http/https), block ` + "`file:`, `gopher:`, `dict:`" + `.
3. **Use IMDSv2** on AWS. It requires a PUT to get a session token, which an SSRF over GET can't do.
4. **Egress firewall.** Even if the app forgets to validate, the network refuses the request.
5. **Avoid the feature.** Many "URL preview" features can be done client-side instead.

## DNS rebinding

A sneaky bypass: the attacker controls a domain that resolves to a public IP at first lookup (passes your filter) and then to ` + "`127.0.0.1`" + ` on the next (when the fetcher actually connects). Mitigation: resolve once, **pin to that IP**, and connect to it explicitly.
`,
	},
	{
		Slug:    "jwt",
		Title:   "JWT pitfalls",
		Summary: "alg:none, weak keys, algorithm confusion, missing audience checks — why JWT is harder than it looks.",
		Tags:    []string{"owasp-a07", "jwt"},
		Content: `# JWT pitfalls

JWT (JSON Web Tokens) are a standardised way to ship signed claims around. They're also one of the most consistently misused parts of the modern auth stack.

## Top pitfalls

### alg: none
The RFC defines a "no signature" mode. **Every verifier must reject it.** Buggy ones don't, and an attacker who controls the token can declare ` + "`alg: none`" + ` to skip signature checks entirely.

**Fix:** explicitly pin the expected algorithm in your verifier. Reject anything else.

### Algorithm confusion (HS256 vs RS256)
RSA-signed tokens (RS256) use a **public** key to verify. If a verifier accepts whatever ` + "`alg`" + ` the token claims and uses the same key as both an HMAC secret and an RSA public key, an attacker can take the public RSA key (often, well, public), HMAC-sign a forged token with it, declare ` + "`alg: HS256`" + `, and pass verification.

**Fix:** pin the algorithm. Don't let the token tell you how to verify itself.

### Weak HMAC keys
HS256 uses a shared secret. If your secret is ` + "`secret`" + ` or any short common string, an attacker brute-forces it offline and forges tokens.

**Fix:** use ` + "`crypto/rand`" + ` to generate at least 256 bits of secret; rotate periodically.

### Missing aud / iss / exp checks
Even a valid signature isn't enough. A token signed for service A is valid bytes to service B if B uses the same key and doesn't check the ` + "`aud`" + ` (audience) claim.

**Fix:** always validate ` + "`exp`" + ` (expiry), ` + "`iss`" + ` (issuer), and ` + "`aud`" + ` (audience).

### JWT for sessions
JWTs are stateless. You can't revoke one short of waiting for it to expire or rotating the signing key. For human sessions, opaque random tokens stored server-side are usually a better fit — easier to revoke and harder to forge.
`,
	},
}

func TheoryBySlug(slug string) *TheoryArticle {
	for i := range Theory {
		if Theory[i].Slug == slug {
			return &Theory[i]
		}
	}
	return nil
}
