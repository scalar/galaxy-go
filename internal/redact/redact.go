// File generated from our OpenAPI spec by Scalar. See README.md for details.

// Package redact masks the credentials this SDK sends wherever the SDK prints
// a request: the debug log, an API error's message and dumps, a transport
// error's URL, and the headers a redirect may not carry to another origin.
package redact

import (
	"bytes"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// SensitiveHeaders are the headers a credential travels in, lower-cased: the
// conventional credential headers, plus every header this SDK's auth schemes
// send a credential in. Their values are masked before a request or response
// is printed, and they are dropped from a redirect to another origin.
var SensitiveHeaders = []string{"authorization", "proxy-authorization", "api-key", "x-api-key", "cookie", "set-cookie", "api_key"}

// SensitiveQueryParams are the query parameters this SDK's auth schemes send a
// credential in. Their values are masked wherever printed text quotes them: the
// request line, a header such as a `Location` or `Link` that echoes the URL,
// or the body.
var SensitiveQueryParams = []string{"api_key"}

// Mask is what a redacted value is replaced with.
const Mask = "***"

// IsSensitiveHeader reports whether name is one of [SensitiveHeaders], in any
// case.
func IsSensitiveHeader(name string) bool {
	for _, sensitive := range SensitiveHeaders {
		if strings.EqualFold(name, sensitive) {
			return true
		}
	}
	return false
}

// Headers returns headers with the value of every [SensitiveHeaders] entry
// replaced, cloning only when one is present, so the headers passed in are
// never changed.
func Headers(headers http.Header) http.Header {
	var redacted http.Header
	for _, name := range SensitiveHeaders {
		values := headers.Values(name)
		if len(values) == 0 {
			continue
		}
		if redacted == nil {
			redacted = headers.Clone()
		}
		redacted.Del(name)
		for range values {
			redacted.Add(name, Mask)
		}
	}
	if redacted == nil {
		return headers
	}
	return redacted
}

// CommonQueryParams are query parameters that carry a credential in many
// APIs, whatever this SDK's own auth schemes use: OAuth tokens, signed-URL
// signatures and the like. [Text] masks them beside [SensitiveQueryParams], so
// a URL a server returns prints no more than one the SDK built. They are not
// dropped from a redirect: that follows this SDK's own schemes only.
var CommonQueryParams = []string{"access_token", "api-key", "api_key", "apikey", "auth", "auth_token", "client_assertion", "client_secret", "id_token", "key", "password", "private_token", "refresh_token", "secret", "sig", "signature", "token", "x-amz-credential", "x-amz-security-token", "x-amz-signature", "x-api-key", "x-goog-credential", "x-goog-signature"}

// maskedQueryParams are the names [Text] masks the value of: this SDK's own
// (and a signed fetch's payload and signature fields), then the common ones.
// Empty names are left out, since one would mask every `?=`.
var maskedQueryParams = sync.OnceValue(func() []string {
	names := make([]string, 0, len(SensitiveQueryParams)+len(CommonQueryParams))
	for _, list := range [][]string{SensitiveQueryParams, CommonQueryParams} {
		for _, name := range list {
			if name != "" {
				names = append(names, name)
			}
		}
	}
	return names
})

// Text masks URL userinfo and every credential query value in text, wherever
// they appear in it: the request line, header values such as a `Location` or
// `Link` that echo a URL, the body, and the values of other query parameters
// that nest an encoded URL. It follows the printed-URL rule every SDK target
// shares, in two passes over the whole text: userinfo first, then the query
// values of what that left. Both are plain scans, so they run in linear time
// on a hostile response body; a backtracking pattern would not.
func Text(text []byte) []byte {
	return maskQueryValues(maskUserinfo(text))
}

// maskUserinfo masks the userinfo of every URL quoted in text, where a token
// often rides (`https://user:token@host`). A run starts at every `//`, or at
// its JSON-escaped spelling `\/\/` that an encoder escaping slashes writes,
// with no scheme required, and goes on to the first whitespace, `"`, `<`, `>`,
// backtick, `?` or `#`. Everything between the slashes and the run's last `@`
// becomes [Mask]: `/`, `:`, `,`, `'` and `@` are all legal in a password, so
// none of them ends the run, and an `@` in a path masks the host with it, since
// it cannot be told from a password holding a `/`. Printing too much is the
// safe failure.
func maskUserinfo(text []byte) []byte {
	var out []byte
	masked, copied := false, 0
	for i := 0; i < len(text); {
		slashes := runStart(text, i)
		if slashes == 0 {
			i++
			continue
		}
		start := i + slashes
		// `file:///` has an empty authority, so no userinfo follows it and a
		// stack frame keeps its path (`file:///app/@scope/pkg`). The scan goes on
		// at the third slash, so a fourth pairs with it as an ordinary run start.
		// Only `file:` is exempt: after any other scheme an extra slash is a typo
		// a URL parser may skip, with the credential still after it.
		if i >= 5 && asciiHasPrefixFold(text[i-5:i], "file:") && (hasPrefixAt(text, start, "/") || hasPrefixAt(text, start, `\/`)) {
			i = start
			continue
		}
		end := start
		for end < len(text) && !endsUserinfoRun(text[end]) {
			end++
		}
		// Searched back within this run only, so each byte is looked at a
		// bounded number of times however many runs the text holds.
		if at := bytes.LastIndexByte(text[start:end], '@'); at >= 0 {
			out = append(out, text[copied:start]...)
			out = append(out, Mask...)
			masked, copied = true, start+at
		}
		i = end
	}
	if !masked {
		return text
	}
	return append(out, text[copied:]...)
}

// runStart is the length of the run start at text[i]: 2 for `//`, 4 for its
// JSON-escaped `\/\/`, 0 for neither.
func runStart(text []byte, i int) int {
	switch {
	case hasPrefixAt(text, i, "//"):
		return 2
	case hasPrefixAt(text, i, `\/\/`):
		return 4
	}
	return 0
}

// endsUserinfoRun reports whether b ends a userinfo run: ASCII whitespace,
// or a character no authority holds raw and a body or header quotes a URL
// between (`"`, `<`, `>`, a backtick), or the start of a query or fragment.
func endsUserinfoRun(b byte) bool {
	return isSpace(b) || b == '"' || b == '<' || b == '>' || b == '`' || b == '?' || b == '#'
}

// maskQueryValues masks the value of every credential query parameter in text
// ([SensitiveQueryParams], a signed fetch's fields, [CommonQueryParams]). The
// whole text is scanned, not only what looks like a URL, so a field of a
// printed form body is masked too. A name counts right after a separator, as a
// whole name followed by `=`, and matches ignoring ASCII case only. The
// separators are `?`, `&`, `#` (a token can ride in a fragment), `;`, the
// JSON-escaped `\u0026` that Go's `encoding/json` writes for every `&` in a
// string, and `?`, `&` or `;` percent-encoded any number of times over
// (`%3F`, `%253F`), since a server can echo a whole URL encoded inside another
// parameter's value, as a redirect's `return_to` does. The name and its `=` may
// be encoded the same way. The value, empty or not, becomes [Mask] up to the
// next `&`, `#`, whitespace, `"`, `<`, `>`, backtick, or JSON-escaped `&`, `<`
// or `>`: an encoded `%26` may end a nested value, but stopping there would
// leak the rest of a value a sloppy encoder left half-encoded, and masking too
// much is harmless. `'` and `)` do not end it, since a value can hold them raw.
func maskQueryValues(text []byte) []byte {
	names := maskedQueryParams()
	if len(names) == 0 {
		return text
	}
	var out []byte
	masked, copied := false, 0
	for i := 0; i < len(text); {
		separator := querySeparator(text, i)
		if separator == 0 {
			i++
			continue
		}
		i += separator
		value := 0
		for _, name := range names {
			if value = matchName(text, i, name); value > 0 {
				break
			}
		}
		if value == 0 {
			continue
		}
		i += value
		end := i
		for end < len(text) && !endsQueryValue(text, end) {
			end++
		}
		out = append(out, text[copied:i]...)
		out = append(out, Mask...)
		masked, copied, i = true, end, end
	}
	if !masked {
		return text
	}
	return append(out, text[copied:]...)
}

// querySeparator is the length of the separator a credential name may follow
// at text[i] (see [maskQueryValues]), or 0 when none starts there.
func querySeparator(text []byte, i int) int {
	switch text[i] {
	case '?', '&', '#', ';':
		return 1
	case '\\':
		if jsonEscapeAt(text, i, "0026") {
			return 6
		}
	case '%':
		for _, b := range []byte("?&;") {
			if n := matchEncoded(text, i, b); n > 0 {
				return n
			}
		}
	}
	return 0
}

// matchName is how many bytes at text[i] spell name followed by `=`, each
// byte as written (ASCII letters in either case), percent-encoded at any depth
// in either hex case, or, for a space, `+`; 0 when they do not.
func matchName(text []byte, i int, name string) int {
	j := i
	for k := 0; k < len(name); k++ {
		n := matchByte(text, j, name[k])
		if n == 0 {
			return 0
		}
		j += n
	}
	switch {
	case j < len(text) && text[j] == '=':
		return j + 1 - i
	case matchEncoded(text, j, '=') > 0:
		return j + matchEncoded(text, j, '=') - i
	}
	return 0
}

// matchByte is how many bytes at text[i] spell want: as written, ignoring
// ASCII case only (no Unicode folding, so the Kelvin sign is not a `k`),
// percent-encoded, or `+` for a space; 0 when they do not.
func matchByte(text []byte, i int, want byte) int {
	if i >= len(text) {
		return 0
	}
	if asciiLower(text[i]) == asciiLower(want) || (want == ' ' && text[i] == '+') {
		return 1
	}
	return matchEncoded(text, i, want)
}

// matchEncoded is how many bytes at text[i] spell want percent-encoded at
// any depth (`%3F`, `%253f`, `%25253F`), hex digits in either case and
// letters ignoring ASCII case; 0 when they do not.
func matchEncoded(text []byte, i int, want byte) int {
	if i >= len(text) || text[i] != '%' {
		return 0
	}
	for j := i + 1; j+1 < len(text); j += 2 {
		hi, okHi := hexDigit(text[j])
		lo, okLo := hexDigit(text[j+1])
		if !okHi || !okLo {
			return 0
		}
		if decoded := hi<<4 | lo; asciiLower(decoded) == asciiLower(want) {
			return j + 2 - i
		} else if decoded != '%' {
			return 0
		}
	}
	return 0
}

// endsQueryValue reports whether the byte at text[i] ends a credential value.
func endsQueryValue(text []byte, i int) bool {
	switch b := text[i]; {
	case isSpace(b), b == '&', b == '#', b == '"', b == '<', b == '>', b == '`':
		return true
	case b == '\\':
		return jsonEscapeAt(text, i, "0026") || jsonEscapeAt(text, i, "003c") || jsonEscapeAt(text, i, "003e")
	}
	return false
}

// jsonEscapeAt reports whether text[i:] starts with the JSON escape `\u`
// followed by hex, given in lower case: the `\u` as written, its digits in
// either case (System.Text.Json writes `\u003C`, Go `\u003c`).
func jsonEscapeAt(text []byte, i int, hex string) bool {
	if !hasPrefixAt(text, i, `\u`) || len(text) < i+2+len(hex) {
		return false
	}
	return asciiHasPrefixFold(text[i+2:], hex)
}

// hasPrefixAt reports whether text[i:] starts with prefix.
func hasPrefixAt(text []byte, i int, prefix string) bool {
	return i <= len(text) && bytes.HasPrefix(text[i:], []byte(prefix))
}

// asciiHasPrefixFold reports whether text starts with prefix, given in lower
// case, ignoring ASCII case only.
func asciiHasPrefixFold(text []byte, prefix string) bool {
	if len(text) < len(prefix) {
		return false
	}
	for k := 0; k < len(prefix); k++ {
		if asciiLower(text[k]) != prefix[k] {
			return false
		}
	}
	return true
}

// asciiLower lower-cases an ASCII letter and leaves every other byte alone.
func asciiLower(b byte) byte {
	if 'A' <= b && b <= 'Z' {
		return b + 'a' - 'A'
	}
	return b
}

// isSpace reports whether b is ASCII whitespace: space, tab, line feed,
// carriage return, form feed or vertical tab. No other character counts, so
// a no-break space does not end a run.
func isSpace(b byte) bool {
	switch b {
	case ' ', '\t', '\n', '\r', '\f', '\v':
		return true
	}
	return false
}

// hexDigit is the value of the hex digit b, in either case.
func hexDigit(b byte) (byte, bool) {
	switch {
	case '0' <= b && b <= '9':
		return b - '0', true
	case 'a' <= b && b <= 'f':
		return b - 'a' + 10, true
	case 'A' <= b && b <= 'F':
		return b - 'A' + 10, true
	}
	return 0, false
}

// String is [Text] for a string.
func String(text string) string {
	return string(Text([]byte(text)))
}

// URL is the text of u with its userinfo and credential query values masked.
func URL(u *url.URL) string {
	if u == nil {
		return ""
	}
	return String(u.String())
}

// URLError returns err with the URL a [*url.Error] names masked, keeping its
// operation and cause, so [errors.Is] and [errors.As] still reach the cause. The
// standard client names the full request URL, query credentials and all, in
// every transport error it returns. Any other error is returned as it is.
func URLError(err error) error {
	var urlErr *url.Error
	if err == nil || !errors.As(err, &urlErr) || urlErr != err {
		return err
	}
	masked := String(urlErr.URL)
	return &url.Error{Op: urlErr.Op, URL: masked, Err: maskParseCause(urlErr.Err, urlErr.URL, masked)}
}

// maskParseCause masks what a parse error's cause quotes from the URL when
// that text survives only in a part the masking removed. An unencoded `%` in a
// password fails with `invalid URL escape "%w0"`, three bytes of the password,
// and a password holding a `/` ends the authority early, so its start is read
// as a port: `invalid port ":AbC" after host`. A [url.EscapeError] or
// [url.InvalidHostError] keeps its type, so [errors.As] still matches it. Any
// other cause is wrapped in a [maskedCause] whose message has such quotes as
// [Mask] and every other quoted URL masked by [String] (a transport error can
// quote a server's `Location`), and which unwraps to the cause, so
// [errors.Is] and [errors.As] still reach a sentinel a caller's
// `CheckRedirect` wrapped. A quote the masked URL still shows, such as a bad
// escape in the path, is kept.
func maskParseCause(cause error, original, masked string) error {
	// Each URL the message quotes and the masking changes (a server's `Location`)
	// joins the request URL here, so the short quote its own parse error adds
	// after it (`invalid port ":Ab" after host`) is masked too.
	urls := [][2]string{{original, masked}}
	// A quote counts as hidden when a URL held it and that URL's masked form no
	// longer does. This errs toward masking: a short quote that also happens to
	// sit in the userinfo is masked even where the cause meant another part.
	hidden := func(text string) bool {
		for _, pair := range urls {
			if text != "" && strings.Contains(pair[0], text) && !strings.Contains(pair[1], text) {
				return true
			}
		}
		return false
	}
	switch quoted := cause.(type) {
	case nil:
		return nil
	case url.EscapeError:
		if hidden(string(quoted)) {
			return url.EscapeError(Mask)
		}
		return cause
	case url.InvalidHostError:
		if hidden(string(quoted)) {
			return url.InvalidHostError(Mask)
		}
		return cause
	}
	message := cause.Error()
	var out strings.Builder
	replaced := false
	for {
		start := strings.IndexByte(message, '"')
		if start < 0 {
			break
		}
		// A Go-quoted string (`%q`) runs to the next quote no backslash escapes.
		end := start + 1
		for end < len(message) && message[end] != '"' {
			if message[end] == '\\' {
				end++
			}
			end++
		}
		if end >= len(message) {
			break
		}
		literal := message[start : end+1]
		out.WriteString(message[:start])
		text, err := strconv.Unquote(literal)
		switch {
		case err != nil:
			out.WriteString(literal)
		case hidden(text):
			out.WriteString(strconv.Quote(Mask))
			replaced = true
		case String(text) != text:
			out.WriteString(strconv.Quote(String(text)))
			urls = append(urls, [2]string{text, String(text)})
			replaced = true
		default:
			out.WriteString(literal)
		}
		message = message[end+1:]
	}
	if !replaced {
		return cause
	}
	out.WriteString(message)
	return &maskedCause{message: out.String(), cause: cause}
}

// maskedCause is a cause whose message [maskParseCause] masked. It unwraps to
// the original, so error matching is unchanged; only its printed text differs.
type maskedCause struct {
	message string
	cause   error
}

// Error is the masked message.
func (e *maskedCause) Error() string { return e.message }

// Unwrap returns the original cause.
func (e *maskedCause) Unwrap() error { return e.cause }

// Timeout reports whether the original cause is a timeout. [url.Error.Timeout]
// asks its cause directly, with no unwrapping, so without this a wrapped
// timeout would report false.
func (e *maskedCause) Timeout() bool {
	t, ok := e.cause.(interface{ Timeout() bool })
	return ok && t.Timeout()
}

// Temporary reports whether the original cause is temporary, for
// [url.Error.Temporary], which asks its cause directly as Timeout does.
func (e *maskedCause) Temporary() bool {
	t, ok := e.cause.(interface{ Temporary() bool })
	return ok && t.Temporary()
}

// maxMessageBody is how much of a response body an error message quotes.
// The whole body stays readable on the error itself.
const maxMessageBody = 2048

// MaskedPrefix is body with its credential values masked, then cut after
// maxMessageBody bytes on a character boundary, with "…(truncated)" appended
// when it was cut. Masking comes first, on the whole body: a credential the cut
// would split, such as userinfo whose closing `@` lies past it, is then still
// recognised, and so is one straddling the edge where the SDK stopped reading
// the body, which never reaches the printed prefix. Control characters are left
// as they are, for a caller that quotes the result itself (%q).
func MaskedPrefix(body string) string {
	body = String(body)
	if len(body) <= maxMessageBody {
		return body
	}
	cut := maxMessageBody
	// Step back to a character boundary rather than end on half of one.
	for cut > 0 && !utf8.RuneStart(body[cut]) {
		cut--
	}
	return body[:cut] + truncatedMarker
}

// truncatedMarker ends a body [MaskedPrefix] cut.
const truncatedMarker = "…(truncated)"

// MessageBody is body made fit for a one-line error message: [MaskedPrefix],
// with control characters (line breaks, terminal escapes, bidirectional
// overrides) written as Go escapes, so a hostile body cannot forge log lines or
// restyle a terminal.
func MessageBody(body string) string {
	var out strings.Builder
	for _, r := range MaskedPrefix(body) {
		if r == utf8.RuneError || unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			quoted := strconv.QuoteRuneToASCII(r)
			out.WriteString(quoted[1 : len(quoted)-1])
			continue
		}
		out.WriteRune(r)
	}
	return out.String()
}
