package change

import (
	"bytes"
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

func unsafeEntry(info os.FileInfo) bool {
	return info.Sys().(*syscall.Win32FileAttributeData).FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0
}

// A handle with no sharing stays exclusive until process exit or Close.
func lock(n string) (*os.File, error) {
	p, err := syscall.UTF16PtrFromString(n)
	if err != nil {
		return nil, err
	}
	h, err := syscall.CreateFile(p, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(h), n)
	info, err := f.Stat()
	if err != nil || unsafeEntry(info) || !info.Mode().IsRegular() {
		f.Close()
		return nil, fmt.Errorf("unsafe lock %s", n)
	}
	return f, nil
}

var advapi = syscall.NewLazyDLL("advapi32.dll")
var convertSD = advapi.NewProc("ConvertStringSecurityDescriptorToSecurityDescriptorW")
var getDACL = advapi.NewProc("GetSecurityDescriptorDacl")
var getSecurity = advapi.NewProc("GetNamedSecurityInfoW")

// Construct a protected DACL with one full-access ACE for the process user.
// Go's os.Chmod only controls the read-only attribute on Windows.
func userSD() (syscall.Handle, error) {
	process, err := syscall.GetCurrentProcess()
	if err != nil {
		return 0, err
	}
	var token syscall.Token
	if err = syscall.OpenProcessToken(process, syscall.TOKEN_QUERY, &token); err != nil {
		return 0, err
	}
	defer token.Close()
	user, err := token.GetTokenUser()
	if err != nil {
		return 0, err
	}
	sid, err := user.User.Sid.String()
	if err != nil {
		return 0, err
	}
	s, err := syscall.UTF16PtrFromString("D:P(A;;FA;;;" + sid + ")")
	if err != nil {
		return 0, err
	}
	var sd syscall.Handle
	ok, _, err := convertSD.Call(uintptr(unsafe.Pointer(s)), 1, uintptr(unsafe.Pointer(&sd)), 0)
	if ok == 0 {
		return 0, err
	}
	return sd, nil
}

type aclHeader struct {
	Revision, Reserved   byte
	Size, Count, Padding uint16
}

func aclBytes(acl *aclHeader) []byte {
	if acl == nil || acl.Size < 8 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(acl)), int(acl.Size))
}

func private(n string, _ os.FileInfo) bool {
	p, err := syscall.UTF16PtrFromString(n)
	if err != nil {
		return false
	}
	expected, err := userSD()
	if err != nil {
		return false
	}
	defer syscall.LocalFree(expected)
	var present, def int32
	var want, got *aclHeader
	ok, _, _ := getDACL.Call(uintptr(expected), uintptr(unsafe.Pointer(&present)), uintptr(unsafe.Pointer(&want)), uintptr(unsafe.Pointer(&def)))
	if ok == 0 || present == 0 || want == nil {
		return false
	}
	var actual syscall.Handle
	// SE_FILE_OBJECT = 1, DACL_SECURITY_INFORMATION = 4.
	code, _, _ := getSecurity.Call(uintptr(unsafe.Pointer(p)), 1, 4, 0, 0, uintptr(unsafe.Pointer(&got)), 0, uintptr(unsafe.Pointer(&actual)))
	if code != 0 {
		return false
	}
	defer syscall.LocalFree(actual)
	return bytes.Equal(aclBytes(want), aclBytes(got))
}

func createPrivate(n string) (*os.File, error) {
	p, err := syscall.UTF16PtrFromString(n)
	if err != nil {
		return nil, err
	}
	sd, err := userSD()
	if err != nil {
		return nil, err
	}
	defer syscall.LocalFree(sd)
	sa := syscall.SecurityAttributes{SecurityDescriptor: uintptr(sd)}
	sa.Length = uint32(unsafe.Sizeof(sa))
	h, err := syscall.CreateFile(p, syscall.GENERIC_WRITE, syscall.FILE_SHARE_READ, &sa, syscall.CREATE_NEW, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(h), n)
	if !private(n, nil) {
		f.Close()
		os.Remove(n)
		return nil, fmt.Errorf("private ACL unavailable on %s", n)
	}
	return f, nil
}

func readLock(name string) (*os.File, bool, error) {
	p, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return nil, false, err
	}
	h, err := syscall.CreateFile(p, syscall.GENERIC_READ, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err == syscall.Errno(32) {
		return nil, true, nil
	}
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	f := os.NewFile(uintptr(h), name)
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, false, err
	}
	if unsafeEntry(info) || !info.Mode().IsRegular() {
		f.Close()
		return nil, false, fmt.Errorf("unsafe lock %s", name)
	}
	return f, false, nil
}
