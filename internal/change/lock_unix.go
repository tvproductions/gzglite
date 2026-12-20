//go:build darwin || linux

package change

import (
	"os"
	"syscall"
)

func unsafeEntry(info os.FileInfo) bool { return info.Mode()&os.ModeSymlink != 0 }
func private(_ string, info os.FileInfo) bool {
	return info.Mode().Perm() == 0600 && info.Sys().(*syscall.Stat_t).Uid == uint32(os.Geteuid())
}

func createPrivate(n string) (*os.File, error) {
	return os.OpenFile(n, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
}

func lock(n string) (*os.File, error) {
	f, err := os.OpenFile(n, os.O_RDWR|os.O_CREATE|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0600)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func readLock(name string) (*os.File, bool, error) {
	f, err := os.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, false, err
	}
	if !info.Mode().IsRegular() {
		f.Close()
		return nil, false, syscall.EINVAL
	}
	err = syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB)
	if err == syscall.EWOULDBLOCK {
		f.Close()
		return nil, true, nil
	}
	if err != nil {
		f.Close()
		return nil, false, err
	}
	return f, false, nil
}
