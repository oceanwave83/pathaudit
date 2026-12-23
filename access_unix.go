//go:build !windows
// +build !windows

package main

import "syscall"

func searchPermission(path string) error {
	return syscall.Access(path, syscall.X_OK)
}
