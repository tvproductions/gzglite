package change

import (
	"syscall"
	"unsafe"
)

var moveFileEx = syscall.NewLazyDLL("kernel32.dll").NewProc("MoveFileExW")

func replace(src, dst string) error                               { return move(src, dst, 1|8) }
func publish(src, dst string, _ func(string) error) error         { return move(src, dst, 8) }
func replaceWithSync(src, dst string, _ func(string) error) error { return replace(src, dst) }
func move(src, dst string, flags uintptr) error {
	from, err := syscall.UTF16PtrFromString(src)
	if err != nil {
		return err
	}
	to, err := syscall.UTF16PtrFromString(dst)
	if err != nil {
		return err
	}
	// MOVEFILE_REPLACE_EXISTING | MOVEFILE_WRITE_THROUGH.
	ok, _, err := moveFileEx.Call(uintptr(unsafe.Pointer(from)), uintptr(unsafe.Pointer(to)), flags)
	if ok == 0 {
		return err
	}
	return nil
}

// Windows has no directory fsync. Journal and regular-file renames use
// MOVEFILE_WRITE_THROUGH after FlushFileBuffers on the staged file.
func syncDir(string) error { return nil }
