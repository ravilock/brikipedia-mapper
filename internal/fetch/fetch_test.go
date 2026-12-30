package fetch_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/ravilock/brikipedia-mapper/internal/fetch"
)

// dumpFiles maps dump file name -> content served by the fake dumps server.
func dumpFiles(t *testing.T) map[string][]byte {
	return map[string][]byte{
		"ptwiki-20261201-linktarget.sql.gz":                  mustGzip(t, []byte("INSERT INTO linktarget VALUES (1,0,'A');\n")),
		"ptwiki-20261201-page.sql.gz":                        mustGzip(t, []byte("INSERT INTO page VALUES (1,'A');\n")),
		"ptwiki-20261201-pagelinks.sql.gz":                   mustGzip(t, []byte("INSERT INTO pagelinks VALUES (1,1);\n")),
		"ptwiki-20261201-categorylinks.sql.gz":               mustGzip(t, []byte("INSERT INTO categorylinks VALUES (1,'Cat');\n")),
		"ptwiki-20261201-redirect.sql.gz":                    mustGzip(t, []byte("INSERT INTO redirect VALUES (1,2);\n")),
		"ptwiki-20261201-pages-articles-multistream.xml.bz2": mustBzip2Fixture(t),
	}
}

func mustBzip2Fixture(t *testing.T) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString("QlpoOTFBWSZTWfUY/vEAAAHZgAAQAACABSYqAIAgADEA000CUmQ0/UlVqbCxETDguHxdyRThQkPUY/vE")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func mustGzip(t *testing.T, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// requestCounter records GET requests per file name plus a total. When
// failGets is set, every GET is answered with 500 so tests can prove a run
// issued no downloads at all.
type requestCounter struct {
	mu       sync.Mutex
	per      map[string]int
	total    int
	failGets bool
}

func (c *requestCounter) get(name string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.per[name]
}

func (c *requestCounter) all() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.total
}

func (c *requestCounter) breakGets() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.failGets = true
}

// dumpServer serves the given files under /ptwiki/<snapshot>/<name> and
// records how many GET requests each file received.
func dumpServer(t *testing.T, files map[string][]byte) (*httptest.Server, *requestCounter) {
	t.Helper()
	counter := &requestCounter{per: map[string]int{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := filepath.Base(r.URL.Path)
		counter.mu.Lock()
		defer counter.mu.Unlock()
		if r.Method == http.MethodGet {
			if counter.failGets {
				http.Error(w, "server broken on purpose", http.StatusInternalServerError)
				return
			}
			counter.per[name]++
			counter.total++
		}
		body, ok := files[name]
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv, counter
}

func TestFetchRejectsMalformedSnapshot(t *testing.T) {
	srv, counter := dumpServer(t, dumpFiles(t))
	err := fetch.Run(context.Background(), fetch.Options{
		Snapshot: "december",
		Dir:      t.TempDir(),
		BaseURL:  srv.URL,
	})
	if err == nil {
		t.Fatal("Run accepted a malformed snapshot date")
	}
	if counter.all() != 0 {
		t.Errorf("Run issued %d requests despite rejecting the snapshot", counter.all())
	}
}

func TestFetchFailsLoudlyOnMissingDump(t *testing.T) {
	files := dumpFiles(t)
	delete(files, "ptwiki-20261201-redirect.sql.gz")
	srv, _ := dumpServer(t, files)
	dir := t.TempDir()

	err := fetch.Run(context.Background(), fetch.Options{
		Snapshot: "20261201",
		Dir:      dir,
		BaseURL:  srv.URL,
	})
	if err == nil {
		t.Fatal("Run succeeded despite a missing dump file")
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".part") {
			t.Errorf("partial download left behind: %s", e.Name())
		}
	}
}

func TestFetchFailsOnCorruptGzipDownload(t *testing.T) {
	files := dumpFiles(t)
	files["ptwiki-20261201-page.sql.gz"] = []byte("this is not gzip at all")
	srv, _ := dumpServer(t, files)
	dir := t.TempDir()

	err := fetch.Run(context.Background(), fetch.Options{
		Snapshot: "20261201",
		Dir:      dir,
		BaseURL:  srv.URL,
	})
	if err == nil {
		t.Fatal("Run accepted a corrupt gzip dump")
	}
	if _, err := os.Stat(filepath.Join(dir, "ptwiki-20261201-page.sql.gz")); err == nil {
		t.Error("corrupt file was left in the dump directory")
	}
}

func TestFetchFailsOnTruncatedGzipDownload(t *testing.T) {
	files := dumpFiles(t)
	full := files["ptwiki-20261201-page.sql.gz"]
	// Serve only the first half of a valid gzip stream; the server still
	// reports a matching Content-Length, so only decompression can catch it.
	files["ptwiki-20261201-page.sql.gz"] = full[:len(full)/2]
	srv, _ := dumpServer(t, files)
	dir := t.TempDir()

	err := fetch.Run(context.Background(), fetch.Options{
		Snapshot: "20261201",
		Dir:      dir,
		BaseURL:  srv.URL,
	})
	if err == nil {
		t.Fatal("Run accepted a truncated gzip dump")
	}
}

func TestFetchRejectsCorruptBzip2Download(t *testing.T) {
	files := dumpFiles(t)
	files["ptwiki-20261201-pages-articles-multistream.xml.bz2"] = append([]byte("BZh9"), bytes.Repeat([]byte("x"), 4096)...)
	srv, _ := dumpServer(t, files)
	dir := t.TempDir()
	err := fetch.Run(context.Background(), fetch.Options{Snapshot: "20261201", Dir: dir, BaseURL: srv.URL})
	if err == nil {
		t.Fatal("Run accepted a corrupt bzip2 dump")
	}
}

type pauseProgress struct {
	once    sync.Once
	reached chan struct{}
	release chan struct{}
}

func (p *pauseProgress) Write(data []byte) (int, error) {
	p.once.Do(func() {
		close(p.reached)
		<-p.release
	})
	return len(data), nil
}

func TestFetchConcurrentRunsComplete(t *testing.T) {
	srv, _ := dumpServer(t, dumpFiles(t))
	dir := t.TempDir()
	first := &pauseProgress{reached: make(chan struct{}), release: make(chan struct{})}
	second := &pauseProgress{reached: make(chan struct{}), release: make(chan struct{})}
	errs := make(chan error, 2)
	go func() {
		errs <- fetch.Run(context.Background(), fetch.Options{Snapshot: "20261201", Dir: dir, BaseURL: srv.URL, Log: first})
	}()
	<-first.reached
	go func() {
		errs <- fetch.Run(context.Background(), fetch.Options{Snapshot: "20261201", Dir: dir, BaseURL: srv.URL, Log: second})
	}()
	<-second.reached
	close(first.release)
	err := <-errs
	close(second.release)
	secondErr := <-errs
	if err != nil || secondErr != nil {
		t.Fatalf("concurrent fetches failed: %v, %v", err, secondErr)
	}
}

func TestFetchSkipsExistingValidDumps(t *testing.T) {
	files := dumpFiles(t)
	srv, counter := dumpServer(t, files)
	dir := t.TempDir()
	opts := fetch.Options{Snapshot: "20261201", Dir: dir, BaseURL: srv.URL}

	if err := fetch.Run(context.Background(), opts); err != nil {
		t.Fatalf("first Run failed: %v", err)
	}
	// Break the server so any second download attempt fails loudly.
	counter.breakGets()
	if err := fetch.Run(context.Background(), opts); err != nil {
		t.Fatalf("second Run failed despite all dumps already present: %v", err)
	}
	if got := counter.all(); got != len(files) {
		t.Errorf("second Run issued %d GETs total, expected exactly %d (one per file from the first run)", got, len(files))
	}
}

func TestFetchRepairsCorruptExistingDump(t *testing.T) {
	files := dumpFiles(t)
	name := "ptwiki-20261201-page.sql.gz"
	// Pre-seed a same-length but corrupted copy of the dump: a size-only
	// check would wrongly consider it valid. Flipping the first byte breaks
	// the gzip magic without changing the file length.
	corrupt := append([]byte(nil), files[name]...)
	corrupt[0] ^= 0xFF
	srv, counter := dumpServer(t, files)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), corrupt, 0o644); err != nil {
		t.Fatal(err)
	}

	err := fetch.Run(context.Background(), fetch.Options{
		Snapshot: "20261201",
		Dir:      dir,
		BaseURL:  srv.URL,
	})
	if err != nil {
		t.Fatalf("Run failed instead of repairing the corrupt dump: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, files[name]) {
		t.Error("corrupt dump was not replaced with a valid download")
	}
	if counter.get(name) == 0 {
		t.Error("corrupt dump was never re-downloaded")
	}
}

func TestFetchRepairsCorruptExistingBzip2Dump(t *testing.T) {
	files := dumpFiles(t)
	name := "ptwiki-20261201-pages-articles-multistream.xml.bz2"
	corrupt := append([]byte(nil), files[name]...)
	corrupt[len(corrupt)/2] ^= 0xff
	srv, _ := dumpServer(t, files)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), corrupt, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := fetch.Run(context.Background(), fetch.Options{Snapshot: "20261201", Dir: dir, BaseURL: srv.URL}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, files[name]) {
		t.Fatal("corrupt bzip2 dump was not replaced")
	}
}

func TestFetchReportsProgress(t *testing.T) {
	files := dumpFiles(t)
	srv, _ := dumpServer(t, files)
	var log bytes.Buffer

	err := fetch.Run(context.Background(), fetch.Options{
		Snapshot: "20261201",
		Dir:      t.TempDir(),
		BaseURL:  srv.URL,
		Log:      &log,
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	out := log.String()
	if !strings.Contains(out, "ptwiki-20261201-page.sql.gz") {
		t.Errorf("no progress reported for page dump; log was:\n%s", out)
	}
	if !strings.Contains(out, "100%") {
		t.Errorf("progress never reached 100%%; log was:\n%s", out)
	}
}

func TestFetchDownloadsAllDumps(t *testing.T) {
	dir := t.TempDir()
	files := dumpFiles(t)
	srv, _ := dumpServer(t, files)

	err := fetch.Run(context.Background(), fetch.Options{
		Snapshot: "20261201",
		Dir:      dir,
		BaseURL:  srv.URL,
		Log:      io.Discard,
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	for name, want := range files {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Errorf("dump file %s not present after fetch: %v", name, err)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("dump file %s content mismatch", name)
		}
	}
}

// dumps.wikimedia.org rejects the default Go user agent with 403, so every
// request must carry an identifying one.
func TestFetchSendsIdentifyingUserAgent(t *testing.T) {
	files := dumpFiles(t)
	var mu sync.Mutex
	var agents []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		agents = append(agents, r.UserAgent())
		mu.Unlock()
		name := filepath.Base(r.URL.Path)
		body, ok := files[name]
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	}))
	t.Cleanup(srv.Close)

	dir := t.TempDir()
	opts := fetch.Options{Snapshot: "20261201", Dir: dir, BaseURL: srv.URL}
	if err := fetch.Run(context.Background(), opts); err != nil {
		t.Fatalf("first Run failed: %v", err)
	}
	// Second run exercises the HEAD path used by the idempotency check.
	if err := fetch.Run(context.Background(), opts); err != nil {
		t.Fatalf("second Run failed: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(agents) < len(files) {
		t.Fatalf("expected at least %d requests, saw %d", len(files), len(agents))
	}
	for _, ua := range agents {
		if !strings.Contains(ua, "brikipedia-mapper") {
			t.Errorf("request sent user agent %q; expected it to identify brikipedia-mapper", ua)
		}
	}
}
