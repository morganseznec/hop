package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/morganseznec/hop/internal/bucket"
)

func TestSplitS3Pull(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		args           []string
		sources, local string
	}{
		{[]string{"logs/a.log"}, "logs/a.log", ""},
		// A local path, as always: another directory, or a directory here.
		{[]string{"logs/2026/a.log", "out.log"}, "logs/2026/a.log", "out.log"},
		{[]string{"logs/2026/a.log", dir}, "logs/2026/a.log", dir},
		{[]string{"logs/2026/a.log", "out/"}, "logs/2026/a.log", "out/"},
		{[]string{"logs/a.log", "logs/b.log", dir}, "logs/a.log logs/b.log", dir},
		// The brace of the first: s3://, or the same bucket and prefix.
		{[]string{"s3://logs/a.17.log", "s3://logs/a.18.log"}, "s3://logs/a.17.log s3://logs/a.18.log", ""},
		{[]string{"logs/2026/a.17.log", "logs/2026/a.18.log"}, "logs/2026/a.17.log logs/2026/a.18.log", ""},
		{[]string{"logs/a.log", "logs/*.gz"}, "logs/a.log logs/*.gz", ""},
		{[]string{"logs/a", "logs/b", "logs/c"}, "logs/a logs/b logs/c", ""},
	}
	for _, c := range cases {
		sources, local := splitS3Pull(c.args)
		if strings.Join(sources, " ") != c.sources || local != c.local {
			t.Errorf("%q: %q %q, want %q %q", c.args, sources, local, c.sources, c.local)
		}
	}
}

func TestBraceClass(t *testing.T) {
	cases := map[string]string{
		"tc/b2c_2026-11-{17,18}.csv.gz": "tc/b2c_2026-11-1[78].csv.gz",
		"tc/b2c_2026-11-{15..19}.csv":   "tc/b2c_2026-11-1[5-9].csv",
		"tc/app.{1,3,2,7}.log":          "tc/app.[1-37].log",
		"tc/day-{01..03}":               "tc/day-0[1-3]",
		// The same objects cannot be written as one class.
		"tc/{app,db}.log":     "",
		"tc/{15..20}.log":     "",
		"tc/{a,b}/x.log":      "",
		"tc/*/{1,2}.log":      "",
		"tc/{a-b,a-c}.log":    "tc/a-[bc].log",
		"tc/{x-,x]}.log":      "",
		"tc/no-brace.log":     "-",
		"tc/{one}.log":        "-",
		"tc/{1..99999999}.gz": "-",
	}
	for key, want := range cases {
		pre, alts, post, ok := braces(key)
		if !ok {
			if want != "-" {
				t.Errorf("%s: no brace found", key)
			}
			continue
		}
		got, ok := braceClass(pre, alts, post)
		if want == "-" || (want == "") == ok || got != want {
			t.Errorf("%s: %q %v, want %q", key, got, ok, want)
		}
	}
}

func TestS3PullSeveralKeys(t *testing.T) {
	srv := s3Env(t)
	dir := t.TempDir()
	t.Chdir(dir)

	// The keys a shell writes for a brace, to the current directory.
	_, stderr, err := runHop(t, "s3", "pull", "-p", "acme-billing", "acme-b-logs/2026/11/app.log", "acme-b-logs/2026/11/db.log")
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	for name, size := range map[string]int64{"app.log": 1500, "db.log": 20} {
		if st, err := os.Stat(filepath.Join(dir, name)); err != nil || st.Size() != size {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, want := range []string{"hop: 2 objects (1.5 KB)\n", "hop: 2 objects downloaded to .\n"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr lacks %q:\n%s", want, stderr)
		}
	}

	// From the instance command with s3://, a key and a pattern, to a directory. An
	// object both name comes once.
	os.Mkdir("out", 0o700)
	_, stderr, err = runHop(t, "pull", "-p", "acme-billing", "s3://acme-b-logs/2026/readme.txt", "s3://acme-b-logs/2026/11/*.log", "s3://acme-b-logs/2026/11/db.log", "out")
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	if m, _ := filepath.Glob(filepath.Join(dir, "out", "*")); len(m) != 3 || !strings.Contains(stderr, "hop: 3 objects downloaded to out\n") {
		t.Errorf("files %v\n%s", m, stderr)
	}

	// A key that is not there: said, left out, and the command fails at the end.
	os.Remove("app.log")
	_, stderr, err = runHop(t, "s3", "pull", "-p", "acme-billing", "acme-b-logs/2026/11/app.log", "acme-b-logs/2026/11/nope.log")
	if err == nil || err.Error() != "1 of the 2 objects given not found: s3://acme-b-logs/2026/11/nope.log" {
		t.Errorf("missing: %v", err)
	}
	if _, err := os.Stat("app.log"); err != nil || !strings.Contains(stderr, "hop: no such object: s3://acme-b-logs/2026/11/nope.log\n") {
		t.Errorf("app.log %v\n%s", err, stderr)
	}
	before := srv.Count("GetObject")
	_, _, err = runHop(t, "s3", "pull", "-p", "acme-billing", "acme-b-logs/2026/11/a.log", "acme-b-logs/2026/11/b.log")
	if err == nil || err.Error() != "none of the 2 objects given is in the bucket" || srv.Count("GetObject") != before {
		t.Errorf("none there: %v", err)
	}

	// Two of the same name would land on each other.
	srv.Put("acme-b-logs", "2026/12/db.log", []byte("z"), "")
	_, _, err = runHop(t, "s3", "pull", "-p", "acme-billing", "s3://acme-b-logs/2026/11/db.log", "s3://acme-b-logs/2026/12/db.log")
	if err == nil || !strings.Contains(err.Error(), "would both land in db.log: download them one at a time") || srv.Count("GetObject") != before {
		t.Errorf("same name: %v", err)
	}
	// Several objects need a directory, checked before S3 is called.
	calls := len(srv.Calls())
	_, _, err = runHop(t, "s3", "pull", "-p", "acme-billing", "acme-b-logs/2026/11/app.log", "acme-b-logs/2026/11/db.log", "missing/")
	if err == nil || err.Error() != "missing/ is not a directory: several objects need one to land in" || len(srv.Calls()) != calls {
		t.Errorf("not a directory: %v", err)
	}
	_, _, err = runHop(t, "s3", "pull", "-p", "acme-billing", "acme-b-logs/2026/11/app.log", "acme-b-logs/2026/11/db.log", "nope")
	if err == nil || err.Error() != "nope is neither an object (bucket/key) nor a directory here" || len(srv.Calls()) != calls {
		t.Errorf("not a directory: %v", err)
	}
}

func TestS3PullSeveralKeysAsksFirst(t *testing.T) {
	srv := s3Env(t)
	terminal(t, true, true)
	t.Chdir(t.TempDir())
	stdin(t, "n\n")
	_, stderr, err := runHop(t, "s3", "pull", "-p", "acme-billing", "acme-b-logs/2026/11/app.log", "acme-b-logs/2026/11/db.log")
	if !errors.Is(err, errAborted) || !strings.Contains(stderr, "Download 2 objects (1.5 KB) to .? [Y/n]") || srv.Count("GetObject") != 0 {
		t.Errorf("%v\n%s", err, stderr)
	}
}

func TestS3PullQuotedBraces(t *testing.T) {
	s3Env(t)
	t.Chdir(t.TempDir())
	_, stderr, err := runHop(t, "s3", "pull", "-p", "acme-billing", "acme-b-logs/2026/11/app.{17,18}.log")
	if !errors.Is(err, bucket.ErrNotFound) {
		t.Fatalf("%v", err)
	}
	for _, want := range []string{
		"the braces reached hop as they are: the shell expands them only outside quotes, and hop does not",
		"hop s3 pull 's3://acme-b-logs/2026/11/app.1[78].log' takes the same objects, or write the braces outside the quotes",
	} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr lacks %q:\n%s", want, stderr)
		}
	}
	_, stderr, _ = runHop(t, "s3", "pull", "-p", "acme-billing", "acme-b-logs/2026/11/{app,db}.log")
	if !strings.Contains(stderr, "write them outside the quotes: the shell then gives hop one key for each") || strings.Contains(stderr, "hop s3 ls") {
		t.Errorf("stderr:\n%s", stderr)
	}
}
