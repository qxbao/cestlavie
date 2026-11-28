package content

import "bytes"

// stripReviewLines removes the review-state lines of a card (status, sensitive) from the text the content
// version is hashed over: approving a card through the review page must not change which content a Life was
// played on. A line is removed whole, with its newline, when it starts (after indentation and an optional
// list dash) with `status:` or `sensitive:`. (A regexp did this once and was most of the cost of Load.)
func stripReviewLines(raw []byte) []byte {
	if !bytes.Contains(raw, []byte("status:")) && !bytes.Contains(raw, []byte("sensitive:")) {
		return raw
	}
	out := make([]byte, 0, len(raw))
	for len(raw) > 0 {
		nl := bytes.IndexByte(raw, '\n')
		if nl < 0 {
			return append(out, raw...) // only a line with its newline is removed
		}
		if !isReviewLine(raw[:nl]) {
			out = append(out, raw[:nl+1]...)
		}
		raw = raw[nl+1:]
	}
	return out
}

func isReviewLine(line []byte) bool {
	i := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	rest := line[i:]
	if bytes.HasPrefix(rest, []byte("- ")) {
		rest = rest[2:]
	}
	return bytes.HasPrefix(rest, []byte("status:")) || bytes.HasPrefix(rest, []byte("sensitive:"))
}

// stripInlineReviewState removes
// `status: word` / `sensitive: word` (and the whitespace and comma after it) from one-line flow mappings.
func stripInlineReviewState(raw []byte) []byte {
	var out []byte
	last := 0
	for from := 0; from < len(raw); {
		pos, keyLen := nextReviewKey(raw, from)
		if pos < 0 {
			break
		}
		if pos > 0 && isWordByte(raw[pos-1]) { // \b before the key
			from = pos + 1
			continue
		}
		end := pos + keyLen
		for end < len(raw) && isSpaceByte(raw[end]) {
			end++
		}
		word := end
		for end < len(raw) && (raw[end] >= 'a' && raw[end] <= 'z' || raw[end] >= 'A' && raw[end] <= 'Z') {
			end++
		}
		if end == word { // [A-Za-z]+ needs at least one letter
			from = pos + 1
			continue
		}
		for end < len(raw) && isSpaceByte(raw[end]) {
			end++
		}
		if end < len(raw) && raw[end] == ',' {
			end++
		}
		for end < len(raw) && (raw[end] == ' ' || raw[end] == '\t') {
			end++
		}
		out = append(out, raw[last:pos]...)
		last = end
		from = end
	}
	if last == 0 {
		return raw
	}
	return append(out, raw[last:]...)
}

// nextReviewKey finds the next `status:` or `sensitive:` at or after from.
func nextReviewKey(raw []byte, from int) (pos, keyLen int) {
	a := bytes.Index(raw[from:], []byte("status:"))
	b := bytes.Index(raw[from:], []byte("sensitive:"))
	switch {
	case a < 0 && b < 0:
		return -1, 0
	case b < 0 || a >= 0 && a < b:
		return from + a, len("status:")
	default:
		return from + b, len("sensitive:")
	}
}

func isWordByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isSpaceByte(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' }
