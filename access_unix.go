//go:build unix
// +build unix

package main

import "syscall"

func searchPermission(path string) error {
	return syscall.Access(path, syscall.X_OK)
}
