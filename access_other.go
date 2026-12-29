//go:build !unix && !windows
// +build !unix,!windows

package main

func searchPermission(path string) error {
	return nil
}
