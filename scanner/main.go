// Command scanner checks whether websites support post-quantum key exchange.
//
// It connects to each host twice:
//  1. with normal settings, to check the site is up and record the TLS
//     version and certificate type.
//  2. offering ONLY the hybrid post-quantum group X25519MLKEM768.
//     If the handshake works and that group was used, the server supports
//     post-quantum key exchange.
//
// Usage:
//
//	go run ./scanner -host example.com          check one site
//	go run ./scanner                            check every tool in data/tools.csv,
//	                                            write results/ and update README.md
package main

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/tls"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

type Tool struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Host     string `json:"host"`
}

type Result struct {
	Tool
	Status     string `json:"status"` // "yes", "partial", "no" or "error"
	TLSVersion string `json:"tls_version,omitempty"`
	CertKey    string `json:"cert_key,omitempty"`
	Error      string `json:"error,omitempty"`
}

type Report struct {
	CheckedAt string   `json:"checked_at"`
	Method    string   `json:"method"`
	Results   []Result `json:"results"`
}

const method = "Five TLS 1.3 handshakes offering only X25519MLKEM768 (hybrid ML-KEM). yes: all that got an answer worked. partial: some worked, some were refused. no: all were refused."

var (
	timeout  = 10 * time.Second
	insecure bool // only for local tests against self-signed servers
)

func dial(host, port string, cfg *tls.Config) (*tls.Conn, error) {
	d := &net.Dialer{Timeout: timeout}
	var err error
	for attempt := 0; attempt < 2; attempt++ {
		var c *tls.Conn
		c, err = tls.DialWithDialer(d, "tcp", net.JoinHostPort(host, port), cfg)
		if err == nil {
			return c, nil
		}
		// Only retry on network trouble (can't connect, timeout),
		// not when the server answers and turns us down.
		if !isNetworkTrouble(err) {
			break
		}
		if attempt == 0 {
			time.Sleep(2 * time.Second)
		}
	}
	return nil, err
}

func check(t Tool) Result {
	r := Result{Tool: t}
	host, port := t.Host, "443"
	if h, p, err := net.SplitHostPort(t.Host); err == nil {
		host, port = h, p
	}

	// Normal handshake first: tells us the site is reachable at all.
	c, err := dial(host, port, &tls.Config{ServerName: host, InsecureSkipVerify: insecure})
	if err != nil {
		r.Status, r.Error = "error", short(err)
		return r
	}
	st := c.ConnectionState()
	r.TLSVersion = tls.VersionName(st.Version)
	if len(st.PeerCertificates) > 0 {
		r.CertKey = keyType(st.PeerCertificates[0].PublicKey)
	}
	c.Close()

	// Post-quantum only handshakes. Big services run many servers behind
	// one name, and during a rollout only some of them have it switched on.
	// So we try several times and report "partial" if the answers differ.
	yes, no := 0, 0
	var lastErr error
	for i := 0; i < pqAttempts; i++ {
		switch ok, err := pqHandshake(host, port); {
		case err != nil:
			lastErr = err
		case ok:
			yes++
		default:
			no++
		}
	}
	switch {
	case yes > 0 && no > 0:
		r.Status = "partial"
	case yes > 0:
		r.Status = "yes"
	case no > 0:
		r.Status = "no"
	default:
		// The site answered a normal handshake a moment ago, but every
		// post-quantum attempt timed out or couldn't connect.
		r.Status, r.Error = "error", "post-quantum handshake: "+short(lastErr)
	}
	return r
}

// pqAttempts is how many post-quantum handshakes we try per host.
var pqAttempts = 5

// pqHandshake offers only X25519MLKEM768. It returns ok=true if the server
// used it, ok=false if the server turned us down (TLS alert, reset, closed
// connection), and an error only for network trouble where we never got a
// real answer.
func pqHandshake(host, port string) (bool, error) {
	c, err := dial(host, port, &tls.Config{
		ServerName:         host,
		MinVersion:         tls.VersionTLS13,
		CurvePreferences:   []tls.CurveID{tls.X25519MLKEM768},
		InsecureSkipVerify: insecure,
	})
	if err != nil {
		if isNetworkTrouble(err) {
			return false, err
		}
		return false, nil
	}
	defer c.Close()
	// We only offered one group, so a working handshake must have used it.
	// Check anyway, so a library change can never turn into a false ✅.
	return c.ConnectionState().CurveID == tls.X25519MLKEM768, nil
}

// isNetworkTrouble reports errors where we never got a real answer:
// could not connect, or timed out.
func isNetworkTrouble(err error) bool {
	var oe *net.OpError
	var ne net.Error
	return (errors.As(err, &oe) && oe.Op == "dial") || (errors.As(err, &ne) && ne.Timeout())
}

func keyType(k any) string {
	switch v := k.(type) {
	case *rsa.PublicKey:
		return fmt.Sprintf("RSA-%d", v.N.BitLen())
	case *ecdsa.PublicKey:
		return "ECDSA " + v.Curve.Params().Name
	case ed25519.PublicKey:
		return "Ed25519"
	}
	return "other"
}

func short(err error) string {
	s := err.Error()
	if len(s) > 120 {
		s = s[:120] + "..."
	}
	return s
}

func readTools(path string) ([]Tool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	var out []Tool
	for i, row := range rows {
		if i == 0 || len(row) < 3 {
			continue
		}
		out = append(out, Tool{strings.TrimSpace(row[0]), strings.TrimSpace(row[1]), strings.TrimSpace(row[2])})
	}
	return out, nil
}

func scanAll(tools []Tool) []Result {
	res := make([]Result, len(tools))
	sem := make(chan struct{}, 8)
	var wg sync.WaitGroup
	for i, t := range tools {
		wg.Add(1)
		go func(i int, t Tool) {
			defer wg.Done()
			sem <- struct{}{}
			res[i] = check(t)
			<-sem
		}(i, t)
	}
	wg.Wait()
	return res
}

func label(s string) string {
	switch s {
	case "yes":
		return "✅ Yes"
	case "partial":
		return "🟡 Partly"
	case "no":
		return "❌ Not yet"
	}
	return "⚠️ Couldn't test"
}

func table(rep Report) string {
	var b strings.Builder
	yes, partial, tested := 0, 0, 0
	for _, r := range rep.Results {
		if r.Status != "error" {
			tested++
		}
		switch r.Status {
		case "yes":
			yes++
		case "partial":
			partial++
		}
	}
	fmt.Fprintf(&b, "**%d of %d tools tested support post-quantum encryption today.**", yes, tested)
	if partial > 0 {
		fmt.Fprintf(&b, " %d more support it on some of their servers.", partial)
	}
	fmt.Fprintf(&b, " Last checked: %s.\n\n", rep.CheckedAt)

	// Keep the CSV's category order.
	var cats []string
	seen := map[string]bool{}
	for _, r := range rep.Results {
		if !seen[r.Category] {
			seen[r.Category] = true
			cats = append(cats, r.Category)
		}
	}
	for _, c := range cats {
		fmt.Fprintf(&b, "#### %s\n\n| Tool | Post-quantum encryption | Host we tested | TLS |\n|---|---|---|---|\n", c)
		var rows []Result
		for _, r := range rep.Results {
			if r.Category == c {
				rows = append(rows, r)
			}
		}
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
		for _, r := range rows {
			tlsv := r.TLSVersion
			if tlsv == "" {
				tlsv = "-"
			}
			fmt.Fprintf(&b, "| %s | %s | `%s` | %s |\n", r.Name, label(r.Status), r.Host, tlsv)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func updateReadme(path, tbl string) error {
	const start, end = "<!-- TABLE:START -->", "<!-- TABLE:END -->"
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	s := string(data)
	i, j := strings.Index(s, start), strings.Index(s, end)
	if i < 0 || j < i {
		return errors.New("table markers not found in " + path)
	}
	s = s[:i+len(start)] + "\n" + tbl + s[j:]
	return os.WriteFile(path, []byte(s), 0o644)
}

// appendHistory adds this run's rows to the history file. If the file
// already has rows for the same date (the scan ran twice that day), they
// are replaced, so each day appears only once.
func appendHistory(path string, rep Report) error {
	rows := [][]string{{"date", "name", "host", "status"}}
	f, err := os.Open(path)
	switch {
	case err == nil:
		old, err := csv.NewReader(f).ReadAll()
		f.Close()
		if err != nil {
			return fmt.Errorf("reading %s: %w", path, err)
		}
		for i, row := range old {
			if i == 0 || len(row) == 0 || row[0] == rep.CheckedAt {
				continue
			}
			rows = append(rows, row)
		}
	case !errors.Is(err, os.ErrNotExist):
		return err
	}
	for _, r := range rep.Results {
		rows = append(rows, []string{rep.CheckedAt, r.Name, r.Host, r.Status})
	}

	// Write to a temporary file first, so a failed write can't lose history.
	tmp := path + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	w := csv.NewWriter(out)
	w.WriteAll(rows)
	if err := w.Error(); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

func main() {
	one := flag.String("host", "", "check a single host, e.g. example.com or example.com:8443")
	toolsPath := flag.String("tools", "data/tools.csv", "list of tools to check")
	outDir := flag.String("out", "results", "folder for results")
	readme := flag.String("readme", "README.md", "README to update (empty to skip)")
	flag.BoolVar(&insecure, "insecure", false, "skip certificate checks (local testing only)")
	flag.Parse()

	if *one != "" {
		// Accept a pasted URL like https://example.com/login too.
		h := strings.TrimPrefix(strings.TrimPrefix(*one, "https://"), "http://")
		if i := strings.IndexAny(h, "/?#"); i >= 0 {
			h = h[:i]
		}
		*one = h
		r := check(Tool{Name: *one, Host: *one})
		fmt.Printf("%s\n  Post-quantum encryption: %s\n", *one, label(r.Status))
		if r.TLSVersion != "" {
			fmt.Printf("  TLS version: %s\n  Certificate key: %s\n", r.TLSVersion, r.CertKey)
		}
		if r.Error != "" {
			fmt.Printf("  Error: %s\n", r.Error)
		}
		switch r.Status {
		case "no":
			fmt.Println("  Tip: ask your host or CDN about hybrid ML-KEM (X25519MLKEM768). Often it's a software update.")
		case "partial":
			fmt.Println("  Some of the servers behind this name support it and some don't. A rollout may be in progress.")
		}
		return
	}

	tools, err := readTools(*toolsPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "reading tools:", err)
		os.Exit(1)
	}
	if len(tools) == 0 {
		fmt.Fprintln(os.Stderr, "no tools found in", *toolsPath)
		os.Exit(1)
	}
	rep := Report{CheckedAt: time.Now().UTC().Format("2006-01-02"), Method: method, Results: scanAll(tools)}

	// If most hosts failed, the problem is probably our network, not them.
	// Don't publish a broken table; keep last week's results instead.
	failed := 0
	for _, r := range rep.Results {
		if r.Status == "error" {
			failed++
		}
	}
	if failed*2 > len(rep.Results) {
		fmt.Fprintf(os.Stderr, "%d of %d hosts failed, so not publishing this run. Last good results are kept.\n", failed, len(rep.Results))
		for _, r := range rep.Results {
			if r.Status == "error" {
				fmt.Fprintf(os.Stderr, "  %s: %s\n", r.Host, r.Error)
			}
		}
		os.Exit(1)
	}

	must(os.MkdirAll(*outDir, 0o755))
	js, _ := json.MarshalIndent(rep, "", "  ")
	must(os.WriteFile(*outDir+"/latest.json", js, 0o644))
	must(appendHistory(*outDir+"/history.csv", rep))
	if *readme != "" {
		must(updateReadme(*readme, table(rep)))
	}
	for _, r := range rep.Results {
		fmt.Printf("%-32s %-10s %s %s\n", r.Name, r.Status, r.TLSVersion, r.Error)
	}
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
