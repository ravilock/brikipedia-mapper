// Package fetch downloads the Wikimedia ptwiki dump files required by the
// ingestion pipeline into a local dump directory.
package fetch

import (
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// DefaultBaseURL is the official Wikimedia dumps host.
const DefaultBaseURL = "https://dumps.wikimedia.org"

// userAgent identifies this tool to dumps.wikimedia.org, which rejects
// requests carrying the default Go user agent.
const userAgent = "brikipedia-mapper (ptwiki graph ingestion; https://github.com/ravilock/brikipedia-mapper)"

// dumpFiles are the five ptwiki dump files the pipeline needs: four SQL-table
// dumps (gzipped) plus the pages-articles multistream XML dump (bzip2).
var dumpFiles = []string{
	"page.sql.gz",
	"pagelinks.sql.gz",
	"categorylinks.sql.gz",
	"redirect.sql.gz",
	"pages-articles-multistream.xml.bz2",
}

// Options configures a fetch run.
type Options struct {
	// Snapshot is the Wikimedia dump date, e.g. "20261201".
	Snapshot string
	// Dir is the local dump directory; it is created if missing.
	Dir string
	// BaseURL overrides the dump host (defaults to DefaultBaseURL).
	BaseURL string
	// Log receives progress reporting; nil means io.Discard.
	Log io.Writer
}

// Run downloads all required dump files for the snapshot into Dir.
func Run(ctx context.Context, opts Options) error {
	if opts.BaseURL == "" {
		opts.BaseURL = DefaultBaseURL
	}
	if !validSnapshot(opts.Snapshot) {
		return fmt.Errorf("invalid snapshot %q: expected YYYYMMDD (e.g. 20261201)", opts.Snapshot)
	}
	log := opts.Log
	if log == nil {
		log = io.Discard
	}
	if err := os.MkdirAll(opts.Dir, 0o755); err != nil {
		return fmt.Errorf("create dump directory %s: %w", opts.Dir, err)
	}
	for _, suffix := range dumpFiles {
		name := dumpFileName(opts.Snapshot, suffix)
		if err := download(ctx, opts, log, name); err != nil {
			return err
		}
	}
	return nil
}

func validSnapshot(snapshot string) bool {
	if len(snapshot) != 8 {
		return false
	}
	for _, c := range snapshot {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func dumpFileName(snapshot, suffix string) string {
	return fmt.Sprintf("ptwiki-%s-%s", snapshot, suffix)
}

// download fetches one dump file into opts.Dir atomically: the body is
// written to a .part file, verified, then renamed into place. Any failure
// leaves no file behind under the final name. A local file that already
// matches the remote size and verifies cleanly is left untouched, making
// re-runs idempotent.
func download(ctx context.Context, opts Options, log io.Writer, name string) error {
	if localValid(ctx, opts, name) {
		return nil
	}
	url := fmt.Sprintf("%s/ptwiki/%s/%s", opts.BaseURL, opts.Snapshot, name)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("build request for %s: %w", name, err)
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("download %s: %w", name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: unexpected status %s", name, resp.Status)
	}
	part := filepath.Join(opts.Dir, name+".part")
	out, err := os.Create(part)
	if err != nil {
		return fmt.Errorf("create %s: %w", name, err)
	}
	pw := &progressWriter{w: log, name: name, total: resp.ContentLength}
	written, err := io.Copy(out, io.TeeReader(resp.Body, pw))
	pw.finish(written)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(part)
		return fmt.Errorf("write %s: %w", name, err)
	}
	if resp.ContentLength >= 0 && written != resp.ContentLength {
		os.Remove(part)
		return fmt.Errorf("%s: truncated download: got %d bytes, expected %d", name, written, resp.ContentLength)
	}
	if err := verifyDump(name, part); err != nil {
		os.Remove(part)
		return fmt.Errorf("%s: %w", name, err)
	}
	final := filepath.Join(opts.Dir, name)
	if err := os.Rename(part, final); err != nil {
		os.Remove(part)
		return fmt.Errorf("move %s into place: %w", name, err)
	}
	return nil
}

// localValid reports whether the dump already exists locally with the
// expected remote size and verifies cleanly. Any doubt (missing file,
// unreachable host, size mismatch, failed verification) returns false so
// the file is (re-)downloaded.
func localValid(ctx context.Context, opts Options, name string) bool {
	path := filepath.Join(opts.Dir, name)
	info, err := os.Stat(path)
	if err != nil || info.Size() == 0 {
		return false
	}
	size, found, err := remoteSize(ctx, opts, name)
	if err != nil || !found {
		return false
	}
	if size >= 0 && info.Size() != size {
		return false
	}
	return verifyDump(name, path) == nil
}

// remoteSize HEADs the dump URL and returns its Content-Length. found is
// false when the remote does not advertise the file; a negative size means
// the size is unknown (chunked response).
func remoteSize(ctx context.Context, opts Options, name string) (size int64, found bool, err error) {
	url := fmt.Sprintf("%s/ptwiki/%s/%s", opts.BaseURL, opts.Snapshot, name)
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return 0, false, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, false, nil
	}
	return resp.ContentLength, true, nil
}

// progressReportEvery throttles progress lines during long downloads so a
// multi-gigabyte transfer does not flood the log.
const progressReportEvery = 8 << 20 // 8 MiB

// progressWriter reports download progress for one dump file. It emits a
// line every progressReportEvery bytes and a final line via finish.
type progressWriter struct {
	w       io.Writer
	name    string
	total   int64 // -1 when the remote does not advertise the size
	written int64
	last    int64 // written at the last emitted line
}

func (p *progressWriter) Write(b []byte) (int, error) {
	p.written += int64(len(b))
	if p.written-p.last >= progressReportEvery {
		p.report(p.written)
	}
	return len(b), nil
}

// finish emits the closing progress line for the download.
func (p *progressWriter) finish(written int64) {
	if p.last != written || p.total <= 0 || written < p.total {
		p.report(written)
	}
}

func (p *progressWriter) report(written int64) {
	p.last = written
	if p.total > 0 {
		fmt.Fprintf(p.w, "%s: %s / %s (%d%%)\n", p.name, humanBytes(written), humanBytes(p.total), written*100/p.total)
		return
	}
	fmt.Fprintf(p.w, "%s: %s downloaded\n", p.name, humanBytes(written))
}

func humanBytes(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.2f GiB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
	default:
		return fmt.Sprintf("%d B", n)
	}
}

// verifyDump checks that a downloaded file matches the format its extension
// promises: gzipped SQL dumps must decompress cleanly to EOF, and the bzip2
// XML dump must carry the bzip2 magic bytes.
func verifyDump(name, path string) error {
	if strings.HasSuffix(name, ".gz") {
		return verifyGzip(path)
	}
	if strings.HasSuffix(name, ".bz2") {
		return verifyBzip2Magic(path)
	}
	return fmt.Errorf("unknown dump format for %s", name)
}

func verifyGzip(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("corrupt gzip stream: %w", err)
	}
	if _, err := io.Copy(io.Discard, zr); err != nil {
		return fmt.Errorf("corrupt gzip stream: %w", err)
	}
	if err := zr.Close(); err != nil {
		return fmt.Errorf("corrupt gzip stream: %w", err)
	}
	return nil
}

func verifyBzip2Magic(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var magic [3]byte
	if _, err := io.ReadFull(f, magic[:]); err != nil {
		return fmt.Errorf("corrupt bzip2 stream: file too small")
	}
	if string(magic[:]) != "BZh" {
		return fmt.Errorf("corrupt bzip2 stream: missing magic bytes")
	}
	return nil
}
