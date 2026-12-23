/*
Copyright 2026 Pextra Inc.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	https://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package utils

import (
	"errors"
	"io"
	"os"
	"syscall"
)

// copyFile copies a file from srcPath to destPath. It opens the source file, creates the destination file, and copies
// the contents.
func copyFile(srcPath, destPath string) error {
	srcFile, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	destFile, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer destFile.Close()

	if _, err := io.Copy(destFile, srcFile); err != nil {
		return err
	}
	return destFile.Sync()
}

// Rename renames a file from srcPath to destPath using os.Rename. If the rename fails with EXDEV (cross-device
// link), it falls back to copying the file to destPath and then deleting srcPath. Returns an error if the operation fails.
func Rename(srcPath, destPath string) error {
	err := os.Rename(srcPath, destPath)
	if err != nil && errors.Is(err, syscall.EXDEV) {
		// If the error is EXDEV (cross-device link), fall back to copying and deleting
		err = copyFile(srcPath, destPath)
		if err != nil {
			return err
		}
		return os.Remove(srcPath)
	}
	return nil
}
