package labs

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Result is what the API returns after a submission. Feedback is shown
// to the user verbatim — write it like a friendly tutor would.
type Result struct {
	Success  bool   `json:"success"`
	Feedback string `json:"feedback"`
}

// Validate runs the lab-specific check. Each branch is a tiny pure model
// of the underlying vulnerability — no real exploitation happens here.
func Validate(labID, payload string) (Result, error) {
	lab := CatalogByID(labID)
	if lab == nil {
		return Result{}, errors.New("unknown lab")
	}
	payload = strings.TrimSpace(payload)
	if payload == "" {
		return Result{Feedback: "Empty submission — try again."}, nil
	}

	switch labID {
	case "open-redirect-warmup":
		return validateOpenRedirect(payload), nil
	case "sqli-login-bypass":
		return validateSQLiLoginBypass(payload), nil
	case "reflected-xss":
		return validateReflectedXSS(payload), nil
	case "idor-orders":
		return validateIDOR(payload), nil
	case "sqli-union":
		return validateSQLiUnion(payload), nil
	case "stored-xss-comment":
		return validateStoredXSS(payload), nil
	case "path-traversal":
		return validatePathTraversal(payload), nil
	case "command-injection-ping":
		return validateCommandInjection(payload), nil
	case "csrf-change-email":
		return validateCSRF(payload), nil
	case "jwt-none-alg":
		return validateJWTNone(payload), nil
	case "weak-reset-token":
		return validateWeakResetToken(payload), nil
	case "ssrf-metadata":
		return validateSSRF(payload), nil
	case "xxe-upload":
		return validateXXE(payload), nil
	case "blind-sqli":
		return validateBlindSQLi(payload), nil
	case "dom-xss-postmessage":
		return validateDOMXSS(payload), nil
	case "nosql-injection":
		return validateNoSQLi(payload), nil
	case "ssti-jinja":
		return validateSSTI(payload), nil
	case "prototype-pollution":
		return validatePrototypePollution(payload), nil
	case "http-request-smuggling":
		return validateRequestSmuggling(payload), nil
	case "subdomain-takeover":
		return validateSubdomainTakeover(payload), nil
	case "insecure-deserialization":
		return validatePickleRCE(payload), nil
	case "ldap-injection":
		return validateLDAPInjection(payload), nil
	case "race-condition-coupon":
		return validateRaceCondition(payload), nil
	case "mass-assignment":
		return validateMassAssignment(payload), nil
	case "redos":
		return validateReDoS(payload), nil
	}
	return Result{Feedback: "No validator wired for this lab."}, nil
}

// ---- individual validators ----

func validateOpenRedirect(p string) Result {
	low := strings.ToLower(p)
	if !strings.Contains(low, "/go?url=") && !strings.Contains(low, "go?url=") {
		return Result{Feedback: "Your URL should include the /go?url= path so the vulnerable handler sees it."}
	}
	// Extract the url= value and require an evil host.
	idx := strings.Index(low, "url=")
	if idx < 0 {
		return Result{Feedback: "Missing url= parameter."}
	}
	target := p[idx+len("url="):]
	// Strip anything after & (other query params).
	if amp := strings.Index(target, "&"); amp >= 0 {
		target = target[:amp]
	}
	target, _ = url.QueryUnescape(target)
	low = strings.ToLower(target)
	if !strings.HasPrefix(low, "http://") && !strings.HasPrefix(low, "https://") && !strings.HasPrefix(low, "//") {
		return Result{Feedback: "Your redirect target should include the scheme (http:// or https://) — otherwise the browser treats it as a same-origin relative path."}
	}
	if strings.Contains(low, "evil.example") || strings.Contains(low, "attacker.example") || strings.Contains(low, "attacker.") {
		return Result{Success: true, Feedback: "✓ The handler will redirect any victim straight to your attacker host. Read the write-up for the fix."}
	}
	return Result{Feedback: "Right shape, but for this lab the attacker host should be evil.example (or any attacker.* domain)."}
}

func validateSQLiLoginBypass(p string) Result {
	low := strings.ToLower(p)
	// We need both an OR with a tautology and a comment terminator (or be admin'-- style).
	hasTautology := strings.Contains(low, "or ") &&
		(strings.Contains(low, "1=1") || strings.Contains(low, "'a'='a") ||
			strings.Contains(low, "1=1") || strings.Contains(low, "true"))
	hasComment := strings.Contains(low, "--") || strings.Contains(low, "#")
	adminTerm := strings.Contains(low, "admin") && hasComment
	if (hasTautology && hasComment) || adminTerm {
		return Result{Success: true, Feedback: "✓ The injected condition is always true and the comment swallows the password check. You're now \"admin\"."}
	}
	if hasTautology && !hasComment {
		return Result{Feedback: "Close — your OR makes the WHERE always true, but the trailing AND password='…' will fail the parse. Terminate with -- or # so the rest of the SQL is ignored."}
	}
	return Result{Feedback: "Think about how the WHERE clause looks after your value is interpolated. You need to (a) end the username string, (b) inject a condition that's always true, and (c) comment out the password check."}
}

func validateReflectedXSS(p string) Result {
	low := strings.ToLower(p)
	hasScript := strings.Contains(low, "<script") && strings.Contains(low, "alert")
	hasEventHandler := regexp.MustCompile(`on\w+\s*=\s*["']?[^"']*alert`).MatchString(low)
	hasJSURL := strings.Contains(low, "javascript:alert")
	hasSVGOnload := strings.Contains(low, "<svg") && strings.Contains(low, "onload")
	if hasScript || hasEventHandler || hasJSURL || hasSVGOnload {
		return Result{Success: true, Feedback: "✓ When the server interpolates your value into the page, the browser parses your payload as live HTML/JS and runs alert(1)."}
	}
	if strings.Contains(low, "alert") {
		return Result{Feedback: "You're calling alert, but it needs to live inside an HTML construct the browser will execute — <script>, an event handler like onerror, a javascript: URL, or <svg onload>."}
	}
	return Result{Feedback: "The page reflects your value into HTML without escaping. Inject something the browser will execute (alert(1) is the canonical proof)."}
}

func validateIDOR(p string) Result {
	id, err := strconv.Atoi(strings.TrimSpace(p))
	if err != nil {
		return Result{Feedback: "Submit just the numeric order ID."}
	}
	if id == 8432 {
		return Result{Feedback: "That's your own order. Try an ID that belongs to a different user."}
	}
	if id == 1 {
		return Result{Success: true, Feedback: "✓ The endpoint returned the CEO's order — the API only checked authentication, not authorization."}
	}
	if id <= 0 {
		return Result{Feedback: "IDs are positive integers. Start from 1."}
	}
	return Result{Feedback: "That ID exists but isn't the one you're after. Order #1 belongs to the CEO."}
}

func validateSQLiUnion(p string) Result {
	low := strings.ToLower(p)
	if !strings.Contains(low, "union") || !strings.Contains(low, "select") {
		return Result{Feedback: "Use UNION SELECT to append a second query."}
	}
	if !strings.Contains(low, "password") && !strings.Contains(low, "hash") {
		return Result{Feedback: "Your UNION runs, but the columns you're selecting don't include the password hash. Aim at the users table."}
	}
	if !strings.Contains(low, "users") {
		return Result{Feedback: "The hashes live in the users table — your SELECT should target it."}
	}
	if !strings.Contains(low, "--") && !strings.Contains(low, "#") && !strings.HasSuffix(strings.TrimSpace(low), ";") {
		return Result{Feedback: "Your UNION looks right, but you need to comment out the rest of the original query (-- or #)."}
	}
	// Looks good — UNION + users + password + comment.
	return Result{Success: true, Feedback: "✓ Two columns, two columns — your UNION matches the shape of the original SELECT and returns admin's hash in place of price."}
}

func validateStoredXSS(p string) Result {
	// Same shape as reflected, but require cookie exfiltration since the lab brief asks for it.
	r := validateReflectedXSS(p)
	if !r.Success {
		return r
	}
	low := strings.ToLower(p)
	if !strings.Contains(low, "document.cookie") && !strings.Contains(low, "cookie") {
		return Result{Feedback: "Your payload would run, but the lab asks for cookie theft — include document.cookie in the exfiltrated data."}
	}
	if !strings.Contains(low, "attacker") && !strings.Contains(low, "evil") && !strings.Contains(low, ".example") {
		return Result{Feedback: "Almost — make sure the cookie is sent to an attacker-controlled host (attacker.example or evil.example for this lab)."}
	}
	return Result{Success: true, Feedback: "✓ Stored payload would run for every visitor and ship their cookies to your endpoint. See the write-up for the layered fix."}
}

func validatePathTraversal(p string) Result {
	low := strings.ToLower(p)
	if !strings.Contains(low, "etc/passwd") {
		return Result{Feedback: "The target file for this lab is /etc/passwd. Your filename should end there."}
	}
	if !strings.Contains(low, "..") {
		return Result{Feedback: "You can't reach /etc from /var/www/invoices/ without parent-directory references (..)."}
	}
	// Count how many ".." segments — should be at least 5.
	count := strings.Count(low, "../") + strings.Count(low, "..\\")
	if count < 4 {
		return Result{Feedback: "Almost — you need enough ../ segments to climb out of /var/www/invoices/. Five levels lands you at /."}
	}
	return Result{Success: true, Feedback: "✓ The filename walks above the invoices directory and the server happily reads /etc/passwd."}
}

func validateCommandInjection(p string) Result {
	if !strings.Contains(p, "id") {
		return Result{Feedback: "The goal is to run the `id` command. Your payload should include it."}
	}
	// Common separators / substitutions.
	separators := []string{";", "&&", "||", "|", "$(", "`"}
	for _, sep := range separators {
		if strings.Contains(p, sep) {
			return Result{Success: true, Feedback: "✓ The shell sees your separator and runs `id` after (or instead of) the ping. Output goes back in the response."}
		}
	}
	return Result{Feedback: "You're naming the right command but not chaining it onto the existing `ping` invocation. Try a shell separator: ; && | $(...) or backticks."}
}

func validateCSRF(p string) Result {
	low := strings.ToLower(p)
	if !strings.Contains(low, "<form") {
		return Result{Feedback: "A self-submitting <form> is the standard pattern. POST it cross-site."}
	}
	if !strings.Contains(low, "method") || !strings.Contains(low, "post") {
		return Result{Feedback: "The vulnerable endpoint is a POST — your form needs method=\"POST\"."}
	}
	if !strings.Contains(low, "/account/email") {
		return Result{Feedback: "Your form should target /account/email on the victim site."}
	}
	if !strings.Contains(low, "new_email") {
		return Result{Feedback: "Include a field named new_email — that's the param the server reads."}
	}
	if !strings.Contains(low, "attacker") && !strings.Contains(low, "evil") {
		return Result{Feedback: "Set the email value to an attacker-controlled address (attacker@evil.example)."}
	}
	hasAutoSubmit := strings.Contains(low, ".submit()") || strings.Contains(low, "onload=")
	if !hasAutoSubmit {
		return Result{Feedback: "Make the form submit itself (a <script> with form.submit() or <body onload=…>) so the victim doesn't have to click."}
	}
	return Result{Success: true, Feedback: "✓ The victim's browser auto-submits your cross-site form. The session cookie rides along, the email gets changed."}
}

func validateJWTNone(p string) Result {
	parts := strings.Split(strings.TrimSpace(p), ".")
	if len(parts) != 3 {
		return Result{Feedback: "A JWT has three dot-separated segments: header.payload.signature. For alg:none, the signature is empty — but the dot is still there."}
	}
	if parts[2] != "" {
		return Result{Feedback: "Almost — when alg=none, the signature segment must be empty (token ends with a trailing dot)."}
	}
	header, err := decodeBase64URL(parts[0])
	if err != nil {
		return Result{Feedback: "Header isn't valid base64url. Make sure to use base64url (no padding, '-' and '_' instead of '+' and '/')."}
	}
	var h map[string]any
	if err := json.Unmarshal(header, &h); err != nil {
		return Result{Feedback: "Header isn't valid JSON."}
	}
	alg, _ := h["alg"].(string)
	if !strings.EqualFold(alg, "none") {
		return Result{Feedback: "Header must declare alg: none — that's the whole point of the bypass."}
	}
	payload, err := decodeBase64URL(parts[1])
	if err != nil {
		return Result{Feedback: "Payload isn't valid base64url."}
	}
	var pl map[string]any
	if err := json.Unmarshal(payload, &pl); err != nil {
		return Result{Feedback: "Payload isn't valid JSON."}
	}
	sub, _ := pl["sub"].(string)
	if !strings.EqualFold(sub, "admin") {
		return Result{Feedback: "The forged token's `sub` claim needs to be \"admin\" to escalate privileges."}
	}
	return Result{Success: true, Feedback: "✓ Header declares alg:none, payload says sub:admin, and the signature is empty. A vulnerable verifier accepts it as admin."}
}

func validateWeakResetToken(p string) Result {
	now := time.Now().Unix()
	for offset := int64(-10); offset <= 10; offset++ {
		input := "42:" + strconv.FormatInt(now+offset, 10)
		sum := md5.Sum([]byte(input))
		if strings.EqualFold(p, hex.EncodeToString(sum[:])) {
			return Result{Success: true, Feedback: "✓ md5('42:<now>') matches — the token is fully predictable. Read the write-up for the fix."}
		}
	}
	return Result{Feedback: "Your hash doesn't match within ±10 seconds of the current time. Recompute md5('42:' + <current unix seconds>)."}
}

func validateSSRF(p string) Result {
	low := strings.ToLower(p)
	if !strings.Contains(low, "169.254.169.254") {
		return Result{Feedback: "The cloud metadata endpoint lives at the link-local IP 169.254.169.254."}
	}
	if !strings.Contains(low, "meta-data") {
		return Result{Feedback: "Close — you've reached IMDS, but you need the /latest/meta-data/... path to read anything useful."}
	}
	if strings.Contains(low, "iam/security-credentials") {
		return Result{Success: true, Feedback: "✓ The fetcher returns the IAM credentials JSON for the EC2 role. With those, an attacker can sign AWS API calls as the instance."}
	}
	return Result{Feedback: "Almost — point at /latest/meta-data/iam/security-credentials/<role> to get the credentials JSON."}
}

func validateXXE(p string) Result {
	low := strings.ToLower(p)
	if !strings.Contains(low, "<!doctype") {
		return Result{Feedback: "XXE relies on a DOCTYPE that declares an external entity."}
	}
	if !strings.Contains(low, "<!entity") {
		return Result{Feedback: "Define an ENTITY inside the DOCTYPE that points at the file you want to read."}
	}
	if !strings.Contains(low, "system") {
		return Result{Feedback: "External entities use the SYSTEM keyword (or PUBLIC) to fetch a URI."}
	}
	if !strings.Contains(low, "file://") {
		return Result{Feedback: "Use a file:// URI to read a local file."}
	}
	if !strings.Contains(low, "/etc/hostname") {
		return Result{Feedback: "The target for this lab is file:///etc/hostname."}
	}
	if !strings.Contains(low, "&") {
		return Result{Feedback: "You've declared the entity, but you also need to **reference** it (e.g. &x;) inside <name>."}
	}
	return Result{Success: true, Feedback: "✓ The parser resolves your external entity, reads /etc/hostname, and the contents appear in the response where <name> was."}
}

func validateBlindSQLi(p string) Result {
	low := strings.ToLower(p)
	if !strings.Contains(low, "sleep") {
		return Result{Feedback: "Blind injection needs a side channel. Timing — SLEEP() in MySQL — is the classic one."}
	}
	if !strings.Contains(low, "substring") && !strings.Contains(low, "substr") && !strings.Contains(low, "mid(") {
		return Result{Feedback: "To leak one character at a time, you need SUBSTRING() (or SUBSTR/MID) so you can compare a single position."}
	}
	if !strings.Contains(low, "='a'") && !strings.Contains(low, "= 'a'") && !strings.Contains(low, "=0x61") {
		return Result{Feedback: "The comparison should test whether the first character equals 'a'."}
	}
	if !strings.Contains(low, "if(") && !strings.Contains(low, "case") {
		return Result{Feedback: "Wrap the SLEEP in an IF (or CASE) so it only fires when the character matches."}
	}
	if !strings.Contains(low, "password") {
		return Result{Feedback: "You're testing a character of the secret — point SUBSTRING at the password column."}
	}
	return Result{Success: true, Feedback: "✓ When the first character of admin's password is 'a', SLEEP fires and the server hangs 5 seconds — an observable side channel even with identical bodies."}
}

func validateDOMXSS(p string) Result {
	low := strings.ToLower(p)
	if !strings.Contains(low, "postmessage") {
		return Result{Feedback: "The widget listens via postMessage — your parent page needs to call it."}
	}
	if !strings.Contains(low, "contentwindow") && !strings.Contains(low, "iframe") {
		return Result{Feedback: "Target the iframe's contentWindow (e.g. document.querySelector('iframe').contentWindow.postMessage(...))."}
	}
	hasInjection := strings.Contains(low, "onerror") || strings.Contains(low, "<svg") ||
		strings.Contains(low, "<script") || strings.Contains(low, "<iframe srcdoc")
	if !hasInjection {
		return Result{Feedback: "Inside innerHTML, plain <script> tags don't execute. Use an <img onerror=...> or <svg onload=...> trick."}
	}
	if !strings.Contains(low, "alert") {
		return Result{Feedback: "Prove execution by calling alert(1)."}
	}
	return Result{Success: true, Feedback: "✓ The widget's message handler skips the origin check and innerHTMLs your payload; the event handler fires alert."}
}

// ---- additional lab validators (16-25) ----

func validateNoSQLi(p string) Result {
	low := strings.ToLower(strings.ReplaceAll(p, " ", ""))
	if !strings.Contains(low, "{") || !strings.Contains(low, "}") {
		return Result{Feedback: "The body should be a JSON object."}
	}
	if !strings.Contains(low, `"username"`) || !strings.Contains(low, "admin") {
		return Result{Feedback: "Target the admin user — include \"username\":\"admin\"."}
	}
	if !strings.Contains(low, `"$ne"`) && !strings.Contains(low, `"$gt"`) && !strings.Contains(low, `"$regex"`) && !strings.Contains(low, `"$exists"`) {
		return Result{Feedback: "Substitute an operator object for the password — $ne, $gt, $regex, $exists all work."}
	}
	if !strings.Contains(low, `"password"`) {
		return Result{Feedback: "Set the password field to your operator object."}
	}
	return Result{Success: true, Feedback: "✓ Mongo's findOne treats the operator object as a query, matches any admin doc with a non-null password, and returns the row."}
}

func validateSSTI(p string) Result {
	if !strings.Contains(p, "{{") || !strings.Contains(p, "}}") {
		return Result{Feedback: "Jinja2 evaluates expressions wrapped in {{ ... }}."}
	}
	inner := strings.TrimSpace(p[strings.Index(p, "{{")+2 : strings.LastIndex(p, "}}")])
	if inner == "" {
		return Result{Feedback: "Empty expression. Put something inside the braces."}
	}
	low := strings.ToLower(inner)
	// Math evaluation is the canonical first proof.
	if strings.Contains(inner, "*") || strings.Contains(inner, "+") {
		return Result{Success: true, Feedback: "✓ A pure-math expression proves the template engine is evaluating user input — the next step is climbing introspection to reach RCE."}
	}
	if strings.Contains(low, "config") || strings.Contains(low, "self") || strings.Contains(low, "__class__") ||
		strings.Contains(low, "__subclasses__") || strings.Contains(low, "__mro__") || strings.Contains(low, "os.") {
		return Result{Success: true, Feedback: "✓ You're touching the Python runtime through the template. From here it's a short walk to arbitrary code execution."}
	}
	return Result{Feedback: "Try {{7*7}} as a first proof, or escalate to {{ config.items() }} / {{ ''.__class__.__mro__[1].__subclasses__() }}."}
}

func validatePrototypePollution(p string) Result {
	if !strings.Contains(p, "{") {
		return Result{Feedback: "Submit a JSON object."}
	}
	if !strings.Contains(p, "__proto__") && !strings.Contains(p, "constructor") {
		return Result{Feedback: "Target a prototype-affecting key: __proto__ or constructor.prototype."}
	}
	if !strings.Contains(p, "isAdmin") && !strings.Contains(p, "is_admin") {
		return Result{Feedback: "Pollute the isAdmin flag — that's what the downstream check reads."}
	}
	low := strings.ToLower(p)
	if !strings.Contains(low, "true") {
		return Result{Feedback: "Set isAdmin to true."}
	}
	return Result{Success: true, Feedback: "✓ The merge walks into __proto__, and Object.prototype.isAdmin becomes true for every plain object in the process."}
}

func validateRequestSmuggling(p string) Result {
	low := strings.ToLower(p)
	hasCL := strings.Contains(low, "content-length")
	hasTE := strings.Contains(low, "transfer-encoding")
	if !hasCL || !hasTE {
		return Result{Feedback: "A CL.TE smuggle needs BOTH Content-Length and Transfer-Encoding headers."}
	}
	if !strings.Contains(low, "chunked") {
		return Result{Feedback: "Transfer-Encoding should be 'chunked'."}
	}
	if !strings.Contains(p, "0") {
		return Result{Feedback: "The chunked body terminates with a line containing just '0'."}
	}
	if !strings.Contains(low, "get /admin") {
		return Result{Feedback: "The smuggled request should be a GET /admin (or another sensitive path) hidden after the chunked terminator."}
	}
	return Result{Success: true, Feedback: "✓ Front-end forwards the whole body based on Content-Length; back-end re-parses and treats your smuggled GET as a brand-new request from the next client in the pipeline."}
}

func validateSubdomainTakeover(p string) Result {
	clean := strings.ToLower(strings.TrimSpace(p))
	clean = strings.TrimSuffix(clean, ".s3.amazonaws.com")
	if clean == "acme-promo" {
		return Result{Success: true, Feedback: "✓ Claim the bucket and AWS will serve your content for promo.acme.example. Anyone who trusts that subdomain now trusts the attacker."}
	}
	if clean == "" {
		return Result{Feedback: "Submit just the bucket name."}
	}
	return Result{Feedback: "That's not the bucket the CNAME points at. Look at the CNAME target in the briefing — it's the part before .s3.amazonaws.com."}
}

func validatePickleRCE(p string) Result {
	clean := strings.TrimSpace(p)
	data, err := base64.StdEncoding.DecodeString(clean)
	if err != nil {
		// Try URL-safe just in case.
		data, err = decodeBase64URL(clean)
		if err != nil {
			return Result{Feedback: "Couldn't base64-decode that. Make sure your value is valid base64."}
		}
	}
	s := string(data)
	// Pickle opcode 'c' followed by 'os\nsystem' is the classic signature.
	hasOS := strings.Contains(s, "os") && strings.Contains(s, "system")
	hasReduce := strings.Contains(s, "R") // REDUCE opcode
	if !hasOS {
		return Result{Feedback: "Decoded payload doesn't reference os.system. Use a __reduce__ that returns (os.system, ('id',))."}
	}
	if !hasReduce {
		return Result{Feedback: "Almost — your payload mentions os but lacks the REDUCE opcode. Pickle the result of __reduce__, don't dump a literal."}
	}
	return Result{Success: true, Feedback: "✓ pickle.loads will execute your __reduce__ tuple — os.system('id') runs at deserialisation time."}
}

func validateLDAPInjection(p string) Result {
	if !strings.Contains(p, ")") {
		return Result{Feedback: "To rewrite the filter you need to close the existing (uid=…) group with a ')'."}
	}
	if !strings.Contains(p, "|") && !strings.Contains(p, "&") {
		return Result{Feedback: "Inject an OR (|) or AND (&) operator to add your own subexpression to the filter."}
	}
	if !strings.Contains(p, "*") {
		return Result{Feedback: "Use a wildcard (*) so your injected subexpression matches anything."}
	}
	low := strings.ToLower(p)
	if !strings.Contains(low, "uid") && !strings.Contains(low, "objectclass") {
		return Result{Feedback: "Your injected expression should still test an existing LDAP attribute — uid=* or objectclass=*."}
	}
	return Result{Success: true, Feedback: "✓ The reshaped filter becomes a tautology — bind succeeds even though the password value is whatever was concatenated after."}
}

func validateRaceCondition(p string) Result {
	low := strings.ToLower(strings.ReplaceAll(p, " ", "-"))
	low = strings.ReplaceAll(low, "_", "-")
	switch low {
	case "race-condition", "race", "toctou", "time-of-check-time-of-use",
		"time-of-check-to-time-of-use", "check-then-act":
		return Result{Success: true, Feedback: "✓ Two concurrent requests pass the check before either writes — the database state hasn't caught up. Atomic UPDATE or row-level lock fixes it."}
	}
	return Result{Feedback: "Close, but not the canonical name. Two answers we accept: 'race condition' or 'TOCTOU' (time-of-check to time-of-use)."}
}

func validateMassAssignment(p string) Result {
	low := strings.ToLower(strings.ReplaceAll(p, " ", ""))
	if !strings.Contains(low, "{") {
		return Result{Feedback: "Submit a JSON body."}
	}
	if !strings.Contains(low, `"email"`) {
		return Result{Feedback: "Include the legitimate fields too — the form would send email and password."}
	}
	if !strings.Contains(low, `"is_admin"`) && !strings.Contains(low, `"isadmin"`) {
		return Result{Feedback: "Add a field the API never meant to be settable — is_admin (or isAdmin)."}
	}
	if !strings.Contains(low, "true") {
		return Result{Feedback: "Set is_admin to true so the role actually escalates."}
	}
	return Result{Success: true, Feedback: "✓ The signup handler maps every key in the body to a column. is_admin=true rides along, and you're an admin from the first request."}
}

func validateReDoS(p string) Result {
	// Heuristic: long string of repeated chars followed by a non-matching char.
	if len(p) < 15 {
		return Result{Feedback: "Too short to cause real backtracking pain. Try at least 20 repeated characters followed by a 'spoiler'."}
	}
	// Count repeated chars at start.
	repeatChar := p[0]
	repeats := 0
	for i := 0; i < len(p); i++ {
		if p[i] != repeatChar {
			break
		}
		repeats++
	}
	if repeats < 15 {
		return Result{Feedback: "The classic shape is a long run of the SAME character ('a' is traditional) followed by one bad character. You need at least ~15 repeats."}
	}
	tail := p[repeats:]
	if tail == "" {
		return Result{Feedback: "Almost — but a fully-matching input won't backtrack. End with one character the regex can't accept (like '!' or '@')."}
	}
	// The tail must be a character that breaks the email match.
	if strings.ContainsAny(tail, "@") {
		return Result{Feedback: "Containing '@' lets the regex match an email — backtracking only happens when the engine has to fail. Try a punctuation like '!' or '#' instead."}
	}
	return Result{Success: true, Feedback: "✓ Each added repeat doubles the number of paths the engine tries before failing. Catastrophic backtracking — measured in seconds for inputs of length ~30."}
}

// ---- helpers ----

func decodeBase64URL(s string) ([]byte, error) {
	// Allow both padded and unpadded base64url.
	s = strings.ReplaceAll(s, "-", "+")
	s = strings.ReplaceAll(s, "_", "/")
	switch len(s) % 4 {
	case 2:
		s += "=="
	case 3:
		s += "="
	}
	return base64.StdEncoding.DecodeString(s)
}
