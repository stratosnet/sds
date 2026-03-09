//go:build windows
// +build windows

package file

import (
	"io/fs"
	"syscall"
)

// timespecFromFiletime converts a Windows FILETIME to a syscall.Timespec.
// Windows FILETIME represents 100-nanosecond intervals since January 1, 1601.
func timespecFromFiletime(ft syscall.Filetime) syscall.Timespec {
	// Convert FILETIME to nanoseconds since epoch
	nsec := ft.Nanoseconds()
	return syscall.Timespec{
		Sec:  nsec / 1e9,
		Nsec: nsec % 1e9,
	}
}

func accessTime(stat fs.FileInfo) syscall.Timespec {
	d := stat.Sys().(*syscall.Win32FileAttributeData)
	return timespecFromFiletime(d.LastAccessTime)
}
