//go:build !linux && !windows

package helper

func RunChild() bool { return false }
