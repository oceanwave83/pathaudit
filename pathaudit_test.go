package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAuditOKAndDuplicate(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a")
	b := filepath.Join(dir, "b")
	if err := os.Mkdir(a, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(b, 0o755); err != nil {
		t.Fatal(err)
	}

	sep := string(os.PathListSeparator)
	path := strings.Join([]string{a, b, a}, sep)
	report := Audit(path, sep)

	if len(report.Entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(report.Entries))
	}
	if report.Entries[0].Status != "ok" || report.Entries[1].Status != "ok" {
		t.Fatalf("expected first two entries to be ok")
	}
	if report.Entries[2].Status != "duplicate" {
		t.Fatalf("expected duplicate status, got %s", report.Entries[2].Status)
	}
	if report.Issues != 1 {
		t.Fatalf("expected 1 issue, got %d", report.Issues)
	}
	if report.CleanedPath(false) != strings.Join([]string{a, b}, sep) {
		t.Fatalf("unexpected cleaned path: %s", report.CleanedPath(false))
	}
}

func TestMissingAndNotDir(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	sep := string(os.PathListSeparator)
	path := strings.Join([]string{filepath.Join(dir, "missing"), file}, sep)
	report := Audit(path, sep)

	if report.Entries[0].Status != "missing" {
		t.Fatalf("expected missing status, got %s", report.Entries[0].Status)
	}
	if report.Entries[1].Status != "notdir" {
		t.Fatalf("expected notdir status, got %s", report.Entries[1].Status)
	}
	if report.Issues != 2 {
		t.Fatalf("expected 2 issues, got %d", report.Issues)
	}
	if report.CleanedPath(false) != "" {
		t.Fatalf("expected empty cleaned path, got %s", report.CleanedPath(false))
	}
	if report.CleanedPath(true) != strings.Join([]string{filepath.Join(dir, "missing"), file}, sep) {
		t.Fatalf("unexpected keep-invalid cleaned path: %s", report.CleanedPath(true))
	}
}

func TestEmptyPath(t *testing.T) {
	sep := string(os.PathListSeparator)
	report := Audit("", sep)
	if len(report.Entries) != 0 {
		t.Fatalf("expected no entries, got %d", len(report.Entries))
	}
	if report.CleanedPath(false) != "" {
		t.Fatalf("expected empty cleaned path, got %s", report.CleanedPath(false))
	}
}

func TestEmptyEntry(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a")
	if err := os.Mkdir(a, 0o755); err != nil {
		t.Fatal(err)
	}
	sep := string(os.PathListSeparator)
	path := sep + a + sep
	report := Audit(path, sep)
	if len(report.Entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(report.Entries))
	}
	if report.Entries[0].Status != "empty" {
		t.Fatalf("expected empty status, got %s", report.Entries[0].Status)
	}
	if report.Entries[2].Status != "duplicate" {
		t.Fatalf("expected duplicate empty status, got %s", report.Entries[2].Status)
	}
	if report.CleanedPath(false) != a {
		t.Fatalf("unexpected cleaned path: %s", report.CleanedPath(false))
	}
}

func TestEmptyAndDotAreDuplicates(t *testing.T) {
	sep := string(os.PathListSeparator)
	report := Audit(sep+".", sep)
	if len(report.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(report.Entries))
	}
	if report.Entries[0].Status != "empty" {
		t.Fatalf("expected empty status, got %s", report.Entries[0].Status)
	}
	if report.Entries[1].Status != "duplicate" {
		t.Fatalf("expected duplicate status, got %s", report.Entries[1].Status)
	}
	if report.Issues != 2 {
		t.Fatalf("expected 2 issues, got %d", report.Issues)
	}
	if report.Cleaned != "." {
		t.Fatalf("expected cleaned path ., got %s", report.Cleaned)
	}
	if report.CleanedPath(false) != "." {
		t.Fatalf("unexpected cleaned path: %s", report.CleanedPath(false))
	}
}

func TestInaccessible(t *testing.T) {
	dir := t.TempDir()
	inaccessible := filepath.Join(dir, "noaccess")
	if err := os.Mkdir(inaccessible, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(inaccessible, 0o700)
	})

	// Skip environments where mode 0000 does not make the directory unreadable,
	// such as running as root.
	if f, err := os.Open(inaccessible); err == nil {
		_, readErr := f.Readdirnames(1)
		f.Close()
		if readErr == nil || errors.Is(readErr, io.EOF) {
			if runtime.GOOS != "windows" && searchPermission(inaccessible) == nil {
				t.Skip("inaccessible directory remains usable")
			}
		}
	}

	sep := string(os.PathListSeparator)
	report := Audit(inaccessible, sep)
	if len(report.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(report.Entries))
	}
	if report.Entries[0].Status != "inaccessible" {
		t.Fatalf("expected inaccessible status, got %s", report.Entries[0].Status)
	}
	if report.Issues != 1 {
		t.Fatalf("expected 1 issue, got %d", report.Issues)
	}
	if report.CleanedPath(false) != "" {
		t.Fatalf("expected empty cleaned path, got %s", report.CleanedPath(false))
	}
	if report.CleanedPath(true) != inaccessible {
		t.Fatalf("unexpected keep-invalid cleaned path: %s", report.CleanedPath(true))
	}
}

func directoryUsable(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	_, readErr := f.Readdirnames(1)
	f.Close()
	if readErr != nil && !errors.Is(readErr, io.EOF) {
		return false
	}
	if runtime.GOOS != "windows" {
		if err := searchPermission(path); err != nil {
			return false
		}
	}
	return true
}

func TestInaccessibleNotReadable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission bits are not enforced on Windows")
	}
	dir := t.TempDir()
	inaccessible := filepath.Join(dir, "execute-only")
	if err := os.Mkdir(inaccessible, 0o111); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(inaccessible, 0o700)
	})
	if directoryUsable(inaccessible) {
		t.Skip("inaccessible directory remains usable")
	}

	sep := string(os.PathListSeparator)
	report := Audit(inaccessible, sep)
	if len(report.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(report.Entries))
	}
	if report.Entries[0].Status != "inaccessible" {
		t.Fatalf("expected inaccessible status, got %s", report.Entries[0].Status)
	}
}

func TestInaccessibleNotExecutable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission bits are not enforced on Windows")
	}
	dir := t.TempDir()
	inaccessible := filepath.Join(dir, "read-only")
	if err := os.Mkdir(inaccessible, 0o444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(inaccessible, 0o700)
	})
	if directoryUsable(inaccessible) {
		t.Skip("inaccessible directory remains usable")
	}

	sep := string(os.PathListSeparator)
	report := Audit(inaccessible, sep)
	if len(report.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(report.Entries))
	}
	if report.Entries[0].Status != "inaccessible" {
		t.Fatalf("expected inaccessible status, got %s", report.Entries[0].Status)
	}
}

func TestTrailingSlashFileIsNotDirectory(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	sep := string(os.PathListSeparator)
	report := Audit(file+string(filepath.Separator), sep)

	if len(report.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(report.Entries))
	}
	if report.Entries[0].Status != "notdir" {
		t.Fatalf("expected notdir status, got %s", report.Entries[0].Status)
	}
	if report.Entries[0].Path != file {
		t.Fatalf("expected cleaned path %s, got %s", file, report.Entries[0].Path)
	}
	if report.CleanedPath(false) != "" {
		t.Fatalf("expected empty cleaned path, got %s", report.CleanedPath(false))
	}
}

func TestEmptyEntryPathIsCurrentDirectory(t *testing.T) {
	sep := string(os.PathListSeparator)
	report := Audit(sep, sep)
	if len(report.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(report.Entries))
	}
	if report.Entries[0].Path != "." {
		t.Fatalf("expected path ., got %s", report.Entries[0].Path)
	}
}

func TestKeepInvalidEmptyEntry(t *testing.T) {
	sep := string(os.PathListSeparator)
	report := Audit(sep, sep)
	if report.CleanedPath(true) != "." {
		t.Fatalf("expected cleaned path ., got %s", report.CleanedPath(true))
	}
	if report.CleanedPath(false) != "" {
		t.Fatalf("expected empty cleaned path, got %s", report.CleanedPath(false))
	}
}
