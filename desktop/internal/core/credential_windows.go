//go:build windows

package core

import (
	"errors"
	"runtime"
	"syscall"
	"unsafe"
)

const persistentCredentials = true

type dataBlob struct {
	size uint32
	data *byte
}

func blob(b []byte) dataBlob {
	if len(b) == 0 {
		return dataBlob{}
	}
	return dataBlob{uint32(len(b)), &b[0]}
}
func cryptCredential(data, entropy []byte, protect bool) ([]byte, error) {
	dll := syscall.NewLazyDLL("crypt32.dll")
	name := "CryptUnprotectData"
	if protect {
		name = "CryptProtectData"
	}
	proc := dll.NewProc(name)
	in, extra, out := blob(data), blob(entropy), dataBlob{}
	r, _, _ := proc.Call(uintptr(unsafe.Pointer(&in)), 0, uintptr(unsafe.Pointer(&extra)), 0, 0, 1, uintptr(unsafe.Pointer(&out)))
	runtime.KeepAlive(data)
	runtime.KeepAlive(entropy)
	if r == 0 || out.data == nil {
		return nil, errors.New("Windows credential protection failed")
	}
	defer syscall.NewLazyDLL("kernel32.dll").NewProc("LocalFree").Call(uintptr(unsafe.Pointer(out.data)))
	if out.size > 65536 {
		return nil, errors.New("invalid protected credential size")
	}
	return append([]byte(nil), unsafe.Slice(out.data, int(out.size))...), nil
}
