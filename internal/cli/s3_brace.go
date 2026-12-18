package cli

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/morganseznec/hop/internal/bucket"
)

// notFoundHint follows "no such object". A key with braces most likely reached hop
// quoted, as written: the shell expands braces only outside quotes, and hop does not.
// hop says so, with the pattern that takes the same objects when there is one. For
// any other key, it says where to look.
func notFoundHint(loc bucket.Location) {
	pre, alts, post, ok := braces(loc.Key)
	if !ok {
		hint("hop s3 ls %s/%s lists what is there", loc.Bucket, printable(loc.Key[:strings.LastIndex(loc.Key, "/")+1]))
		return
	}
	hint("the braces reached hop as they are: the shell expands them only outside quotes, and hop does not")
	if key, ok := braceClass(pre, alts, post); ok {
		hint("hop s3 pull '%s' takes the same objects, or write the braces outside the quotes", printable(bucket.Location{Bucket: loc.Bucket, Key: key}.String()))
		return
	}
	hint("write them outside the quotes: the shell then gives hop one key for each")
}

var braceRange = regexp.MustCompile(`^(\d+)\.\.(\d+)$`)

// braces finds the first brace of s that a shell would expand, {a,b} or {1..9}: what
// comes before it, its choices, and what comes after.
func braces(s string) (pre string, alts []string, post string, ok bool) {
	i := strings.IndexByte(s, '{')
	if i < 0 {
		return "", nil, "", false
	}
	j := strings.IndexByte(s[i:], '}')
	if j < 0 {
		return "", nil, "", false
	}
	inner := s[i+1 : i+j]
	pre, post = s[:i], s[i+j+1:]
	if m := braceRange.FindStringSubmatch(inner); m != nil {
		from, err1 := strconv.Atoi(m[1])
		to, err2 := strconv.Atoi(m[2])
		if err1 != nil || err2 != nil || from > to || to-from > 1000 {
			return "", nil, "", false
		}
		// As zsh does: a leading zero pads every number to the widest.
		width := 0
		if strings.HasPrefix(m[1], "0") || strings.HasPrefix(m[2], "0") {
			width = max(len(m[1]), len(m[2]))
		}
		for n := from; n <= to; n++ {
			v := strconv.Itoa(n)
			alts = append(alts, strings.Repeat("0", max(0, width-len(v)))+v)
		}
		return pre, alts, post, len(alts) > 1
	}
	if !strings.Contains(inner, ",") || strings.ContainsAny(inner, "{") {
		return "", nil, "", false
	}
	return pre, strings.Split(inner, ","), post, true
}

// braceClass writes the choices of a brace as one class of characters, when they
// differ by one character at the same place ({17,18} is 1[78]): the key with the
// class then matches the same objects, and no other. It cannot otherwise.
func braceClass(pre string, alts []string, post string) (string, bool) {
	n := len(alts[0])
	if n == 0 || bucket.HasMeta(pre+post) {
		return "", false
	}
	at := -1
	for i := range n {
		for _, a := range alts {
			if len(a) != n {
				return "", false
			}
			if a[i] != alts[0][i] && at != i {
				if at >= 0 {
					return "", false
				}
				at = i
			}
		}
	}
	if at < 0 {
		return "", false
	}
	var chars []byte
	for _, a := range alts {
		c := a[at]
		if strings.IndexByte(`]-!^\*?[/`, c) >= 0 || c >= 0x80 {
			return "", false
		}
		if !slices.Contains(chars, c) {
			chars = append(chars, c)
		}
	}
	slices.Sort(chars)
	// A run of three or more, 5 6 7 8 9, reads better as 5-9.
	var class strings.Builder
	for i := 0; i < len(chars); {
		j := i
		for j+1 < len(chars) && chars[j+1] == chars[j]+1 {
			j++
		}
		if j-i >= 2 {
			class.WriteString(string(chars[i]) + "-" + string(chars[j]))
		} else {
			class.Write(chars[i : j+1])
		}
		i = j + 1
	}
	after := alts[0][at+1:] + post
	if strings.Contains(after, "/") {
		// The class would stand in a prefix: hop s3 pull takes a pattern in the last
		// level only.
		return "", false
	}
	return pre + alts[0][:at] + "[" + class.String() + "]" + after, true
}
