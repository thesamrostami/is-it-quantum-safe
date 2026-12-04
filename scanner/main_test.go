package main

import (
	"crypto/tls"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func server(t *testing.T, curves []tls.CurveID, maxVer uint16) string {
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	s.TLS = &tls.Config{CurvePreferences: curves, MaxVersion: maxVer}
	s.StartTLS()
	t.Cleanup(s.Close)
	return strings.TrimPrefix(s.URL, "https://")
}

func TestCheck(t *testing.T) {
	insecure = true
	cases := []struct {
		name   string
		host   string
		status string
		tls    string
	}{
		{"pq server", server(t, []tls.CurveID{tls.X25519MLKEM768, tls.X25519}, 0), "yes", "TLS 1.3"},
		{"classic tls1.3", server(t, []tls.CurveID{tls.X25519, tls.CurveP256}, 0), "no", "TLS 1.3"},
		{"tls1.2 only", server(t, nil, tls.VersionTLS12), "no", "TLS 1.2"},
		{"nothing listening", "127.0.0.1:1", "error", ""},
	}
	for _, c := range cases {
		r := check(Tool{Name: c.name, Host: c.host})
		if r.Status != c.status || r.TLSVersion != c.tls {
			t.Errorf("%s: got status=%q tls=%q (err %q), want %q %q", c.name, r.Status, r.TLSVersion, r.Error, c.status, c.tls)
		}
	}
}

// A name served by a mix of upgraded and old servers must show as "partial".
func TestMixedServersArePartial(t *testing.T) {
	insecure = true
	var n atomic.Int32
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	s.TLS = &tls.Config{GetConfigForClient: func(*tls.ClientHelloInfo) (*tls.Config, error) {
		curves := []tls.CurveID{tls.X25519}
		if n.Add(1)%2 == 0 {
			curves = []tls.CurveID{tls.X25519MLKEM768, tls.X25519}
		}
		return &tls.Config{Certificates: s.TLS.Certificates, CurvePreferences: curves}, nil
	}}
	s.StartTLS()
	t.Cleanup(s.Close)

	r := check(Tool{Name: "mixed", Host: strings.TrimPrefix(s.URL, "https://")})
	if r.Status != "partial" {
		t.Errorf("got status %q, want partial", r.Status)
	}
}

// A host that accepts the connection but never answers must show as
// "couldn't test", not "no".
func TestSilentServerIsError(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			t.Cleanup(func() { c.Close() })
		}
	}()
	old := timeout
	timeout = 300 * time.Millisecond
	t.Cleanup(func() { timeout = old })

	r := check(Tool{Name: "silent", Host: ln.Addr().String()})
	if r.Status != "error" {
		t.Errorf("got status %q, want error", r.Status)
	}
}

func TestTableAndReadme(t *testing.T) {
	rep := Report{CheckedAt: "2026-12-04", Results: []Result{
		{Tool: Tool{"B tool", "Cat 1", "b.example"}, Status: "yes", TLSVersion: "TLS 1.3"},
		{Tool: Tool{"A tool", "Cat 1", "a.example"}, Status: "no", TLSVersion: "TLS 1.2"},
		{Tool: Tool{"C tool", "Cat 2", "c.example"}, Status: "error"},
		{Tool: Tool{"D tool", "Cat 2", "d.example"}, Status: "partial", TLSVersion: "TLS 1.3"},
	}}
	tbl := table(rep)
	for _, want := range []string{"**1 of 3 tools tested", "1 more support it on some", "#### Cat 1", "#### Cat 2", "| A tool | ❌ Not yet", "| B tool | ✅ Yes", "| D tool | 🟡 Partly", "⚠️ Couldn't test"} {
		if !strings.Contains(tbl, want) {
			t.Errorf("table missing %q\n%s", want, tbl)
		}
	}
	if strings.Index(tbl, "A tool") > strings.Index(tbl, "B tool") {
		t.Error("rows not sorted by name")
	}

	path := filepath.Join(t.TempDir(), "README.md")
	os.WriteFile(path, []byte("before\n<!-- TABLE:START -->\nold\n<!-- TABLE:END -->\nafter\n"), 0o644)
	if err := updateReadme(path, tbl); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	s := string(got)
	if strings.Contains(s, "old") || !strings.HasPrefix(s, "before\n") || !strings.HasSuffix(s, "<!-- TABLE:END -->\nafter\n") || !strings.Contains(s, "| B tool | ✅ Yes") {
		t.Errorf("README not updated as expected:\n%s", s)
	}
	os.WriteFile(path, []byte("no markers here"), 0o644)
	if updateReadme(path, tbl) == nil {
		t.Error("expected an error when markers are missing")
	}
}

// Running twice on the same day must replace that day's rows, not add
// duplicates. Earlier days must be kept.
func TestHistorySameDayReplaced(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.csv")
	run := func(date, status string) {
		t.Helper()
		rep := Report{CheckedAt: date, Results: []Result{
			{Tool: Tool{"A tool", "Cat", "a.example"}, Status: status},
			{Tool: Tool{"B tool", "Cat", "b.example"}, Status: "no"},
		}}
		if err := appendHistory(path, rep); err != nil {
			t.Fatal(err)
		}
	}
	run("2026-12-01", "no")
	run("2026-12-08", "no")
	run("2026-12-08", "yes") // second run the same day

	got, _ := os.ReadFile(path)
	want := "date,name,host,status\n" +
		"2026-12-01,A tool,a.example,no\n" +
		"2026-12-01,B tool,b.example,no\n" +
		"2026-12-08,A tool,a.example,yes\n" +
		"2026-12-08,B tool,b.example,no\n"
	if string(got) != want {
		t.Errorf("history.csv:\n%s\nwant:\n%s", got, want)
	}
}
