package main

import (
	"errors"
	"os"
	"syscall"
)

func lock(inherited int) (func(), error) {
	lockFile, err := os.OpenFile("/tmp/sites-deploy.lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	fd := lockFile.Fd()
	if inherited > 0 {
		a, _ := lockFile.Stat()
		b, err := os.NewFile(uintptr(inherited), "lock").Stat()
		ast, aok := a.Sys().(*syscall.Stat_t)
		bst, bok := b.Sys().(*syscall.Stat_t)
		if err != nil || !aok || !bok || ast.Dev != bst.Dev || ast.Ino != bst.Ino {
			return nil, errors.New("Inherited descriptor is not the deployment lock")
		}
		fd = uintptr(inherited)
	}
	if err := syscall.Flock(int(fd), syscall.LOCK_EX); err != nil {
		return nil, err
	}
	return func() {
		if inherited == 0 {
			lockFile.Close()
		}
	}, nil
}
