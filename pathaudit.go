package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type Entry struct {
	Index   int    `json:"index"`
	Raw     string `json:"raw"`
	Path    string `json:"path"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

type Report struct {
	Separator string  `json:"separator"`
	Entries   []Entry `json:"entries"`
	Issues    int     `json:"issues"`
	Cleaned   string  `json:"cleaned"`
}

func SplitPath(value, sep string) []string {
	if value == "" {
		return nil
	}
	return strings.Split(value, sep)
}

func normalizePath(p string) string {
	if p == "" {
		return ""
	}
	cleaned := filepath.Clean(p)
	if runtime.GOOS == "windows" {
		cleaned = strings.ToLower(cleaned)
	}
	return cleaned
}

func cleanedPath(p string) string {
	if p == "" {
		return ""
	}
	return filepath.Clean(p)
}

func Audit(value, sep string) Report {
	parts := SplitPath(value, sep)
	entries := make([]Entry, 0, len(parts))
	seen := make(map[string]int)
	issues := 0

	for i, raw := range parts {
		status := "ok"
		message := ""

		if raw == "" {
			status = "empty"
			message = "empty PATH entry resolves to the current directory"
		} else {
			info, err := os.Stat(raw)
			if err != nil {
				if os.IsNotExist(err) {
					status = "missing"
					message = "path does not exist"
				} else {
					status = "inaccessible"
					message = err.Error()
				}
			} else if !info.IsDir() {
				status = "notdir"
				message = "path is not a directory"
			} else {
				// os.Stat can succeed for directories that cannot actually be
				// read or traversed. Open and read one entry to verify that the
				// directory is usable as a PATH entry.
				f, err := os.Open(raw)
				if err != nil {
					status = "inaccessible"
					message = err.Error()
				} else {
					_, readErr := f.Readdirnames(1)
					f.Close()
					if readErr != nil && readErr != io.EOF {
						status = "inaccessible"
						message = readErr.Error()
					}
				}
			}
		}

		normalized := normalizePath(raw)
		if first, ok := seen[normalized]; ok {
			status = "duplicate"
			message = fmt.Sprintf("duplicate of entry %d", first+1)
		} else {
			seen[normalized] = i
		}

		if status != "ok" {
			issues++
		}

		entries = append(entries, Entry{
			Index:   i + 1,
			Raw:     raw,
			Path:    cleanedPath(raw),
			Status:  status,
			Message: message,
		})
	}

	return Report{
		Separator: sep,
		Entries:   entries,
		Issues:    issues,
	}
}

func (r Report) CleanedPath(keepInvalid bool) string {
	seen := make(map[string]bool)
	var parts []string

	for _, entry := range r.Entries {
		if entry.Raw == "" {
			continue
		}

		normalized := normalizePath(entry.Raw)
		if seen[normalized] {
			continue
		}
		seen[normalized] = true

		keep := entry.Status == "ok"
		if !keep && keepInvalid && entry.Status != "duplicate" {
			keep = true
		}
		if keep {
			parts = append(parts, filepath.Clean(entry.Raw))
		}
	}

	return strings.Join(parts, r.Separator)
}
