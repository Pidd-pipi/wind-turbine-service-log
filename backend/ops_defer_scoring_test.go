package main

import (
	"errors"
	"io"
	"strings"
	"testing"
)

type countingCloser struct {
	open   int
	closed int
	max    int
}

type countingWriteCloser struct {
	c *countingCloser
}

func (w *countingWriteCloser) Write(p []byte) (int, error) { return len(p), nil }
func (w *countingWriteCloser) Close() error {
	w.c.closed++
	return nil
}

func (c *countingCloser) writer() opsFileOpener {
	return func(string) (io.WriteCloser, error) {
		c.open++
		if c.open-c.closed > c.max {
			c.max = c.open - c.closed
		}
		return &countingWriteCloser{c: c}, nil
	}
}

func deferSeed() []OpsRecord {
	return []OpsRecord{
		{ID: "d1", Subject: "gearbox noise", Owner: "crew-a", Status: OpsStatusActive, Priority: OpsPriorityHigh, Labels: map[string]string{"site": "s1"}, UpdatedAt: "2026-08-20T00:00:00Z"},
		{ID: "d2", Subject: "brake wear", Owner: "crew-b", Status: OpsStatusQueued, Priority: OpsPriorityLow, Labels: map[string]string{"site": "s2"}, UpdatedAt: "2026-08-21T00:00:00Z"},
	}
}

// TestOpsExportBatchClosesFilesAsItGoes: file handles must be released as the
// batch progresses, not accumulated until the function returns.
func TestOpsExportBatchClosesFilesAsItGoes(t *testing.T) {
	groups := map[string][]OpsRecord{}
	for i := 0; i < 30; i++ {
		groups[string(rune('a'+i%26))+string(rune('0'+i/26))] = deferSeed()
	}
	c := &countingCloser{}
	count, err := opsExportBatchWith(c.writer(), "batch", groups)
	if err != nil {
		t.Fatalf("batch export: %v", err)
	}
	if count != 30*len(deferSeed()) {
		t.Fatalf("exported count: %d", count)
	}
	if c.max > 2 {
		t.Fatalf("export held %d files open at once (loop defer accumulation)", c.max)
	}
}

type failingWriteCloser struct{}

func (failingWriteCloser) Write(p []byte) (int, error) { return 0, errors.New("disk write failed") }
func (failingWriteCloser) Close() error                { return errors.New("close failed") }

// TestOpsExportPreservesWriteError: a write failure must not be overwritten
// by the deferred close.
func TestOpsExportPreservesWriteError(t *testing.T) {
	opener := func(string) (io.WriteCloser, error) { return failingWriteCloser{}, nil }
	_, err := opsExportToFileWith(opener, "out.log", deferSeed())
	if err == nil {
		t.Fatal("expected a write error")
	}
	if !strings.Contains(err.Error(), "disk write failed") {
		t.Fatalf("original write error lost, got: %v", err)
	}
	if strings.Contains(err.Error(), "close failed") {
		t.Fatalf("close error overwrote the original write error: %v", err)
	}
}

type countingReadCloser struct {
	c      *countingCloser
	reader io.Reader
}

func (r *countingReadCloser) Read(p []byte) (int, error) { return r.reader.Read(p) }
func (r *countingReadCloser) Close() error {
	r.c.closed++
	return nil
}

func (c *countingCloser) reader(content string) opsReadOpener {
	return func(string) (io.ReadCloser, error) {
		c.open++
		return &countingReadCloser{c: c, reader: strings.NewReader(content)}, nil
	}
}

// TestOpsImportClosesOnSuccess: a successfully imported file must be closed.
func TestOpsImportClosesOnSuccess(t *testing.T) {
	good := "d1|gearbox noise|active|high|crew-a|2026-08-20T00:00:00Z\n"
	c := &countingCloser{}
	records, err := opsImportFromFileWith(c.reader(good), "in.log")
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("imported: %d", len(records))
	}
	if c.closed != 1 {
		t.Fatalf("file not closed after successful import (closed=%d)", c.closed)
	}
}

// TestOpsImportClosesOnError: a failed import must still release the file.
func TestOpsImportClosesOnError(t *testing.T) {
	bad := "this is not a valid record line\n"
	c := &countingCloser{}
	if _, err := opsImportFromFileWith(c.reader(bad), "in.log"); err == nil {
		t.Fatal("expected a parse error")
	}
	if c.closed != 1 {
		t.Fatalf("file not closed after failed import (closed=%d)", c.closed)
	}
}
