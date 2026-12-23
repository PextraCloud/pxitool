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
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// Rename renames a file or directory from srcPath to destPath using os.Rename. If the rename fails with EXDEV
// (cross-device link), it falls back to copying the source to destPath with `cp -aT` (recursive, preserving
// symlinks, permissions, ownership, timestamps, and xattrs) and then removing the source. Returns an error if
// the operation fails.
func Rename(srcPath, destPath string) error {
	err := os.Rename(srcPath, destPath)
	if err != nil {
		if !errors.Is(err, syscall.EXDEV) {
			return err
		}

		// If the error is EXDEV (cross-device link), fall back to copying and deleting
		if out, err := exec.Command("cp", "-aT", srcPath, destPath).CombinedOutput(); err != nil {
			return fmt.Errorf("failed to copy %s to %s: %w: %s", srcPath, destPath, err, strings.TrimSpace(string(out)))
		}
		return os.RemoveAll(srcPath)
	}
	return nil
}
