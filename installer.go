package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

const installedBinaryPath = "/usr/local/sbin/hail-mary"

func copySelfTo(targetPath string) error {
	sourcePath, err := os.Executable()
	if err != nil {
		return err
	}

	sourceInfo, err := os.Stat(sourcePath)
	if err != nil {
		return err
	}
	if targetInfo, err := os.Stat(targetPath); err == nil && os.SameFile(sourceInfo, targetInfo) {
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return err
	}

	source, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer source.Close()

	target, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}

	_, copyErr := io.Copy(target, source)
	closeErr := target.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}

	if err := os.Chown(targetPath, 0, 0); err != nil && !errors.Is(err, os.ErrPermission) {
		return err
	}
	return os.Chmod(targetPath, 0755)
}
