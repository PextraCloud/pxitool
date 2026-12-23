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
package restore

import (
	"fmt"
	"os"

	"github.com/PextraCloud/pxitool/internal/utils"
)

// checkBackupPath checks if the backup path is valid and returns the absolute path. The backup must exist, and it must
// be a file or directory based on the requireDir flag.
//
// See also checkDestPath, which is similar but allows the destination path not to exist.
func checkBackupPath(backupPath string, requireDir bool) (string, error) {
	var fi os.FileInfo
	var err error

	cleanedBackupPath, ok := utils.IsFilesystemPath(backupPath)
	if !ok {
		return "", fmt.Errorf("backup path is not a valid filesystem path: %s", backupPath)
	} else if fi, err = os.Stat(cleanedBackupPath); err != nil {
		return "", fmt.Errorf("failed to stat backup %s: %w", cleanedBackupPath, err)
	}

	if requireDir == fi.IsDir() {
		return cleanedBackupPath, nil
	} else if fi.IsDir() {
		// The backup must be a file, not a directory
		return "", fmt.Errorf("backup %s is a directory, not a file", cleanedBackupPath)
	} else {
		// The backup must be a directory, not a file
		return "", fmt.Errorf("backup %s is a file, not a directory", cleanedBackupPath)
	}
}

// checkDestPath checks if the destination path is valid and returns the absolute path. The destination is not required
// to exist, a boolean is returned indicating whether the destination path exists. A missing destination is the case
// when restoring a backup to a new volume. If the destination exists, the function will check if it is a file or
// directory based on the requireDir flag.
//
// See also checkBackupPath, which is similar but requires the backup path to exist.
func checkDestPath(destPath string, requireDir bool) (string, bool, error) {
	// Very similar to checkBackupPath, but allows the destination path not to exist, and returns a boolean indicating
	// whether it exists.
	var fi os.FileInfo
	var err error

	cleanedDestPath, ok := utils.IsFilesystemPath(destPath)
	if !ok {
		return "", false, fmt.Errorf("destination path is not a valid filesystem path: %s", destPath)
	} else if fi, err = os.Stat(cleanedDestPath); err != nil && !os.IsNotExist(err) {
		return "", false, fmt.Errorf("failed to stat destination %s: %w", cleanedDestPath, err)
	}

	if os.IsNotExist(err) {
		// Destination does not exist, return
		return cleanedDestPath, false, nil
	}

	// Destination exists, perform checks
	if requireDir == fi.IsDir() {
		return cleanedDestPath, true, nil
	} else if fi.IsDir() {
		// The destination must be a file, not a directory
		return "", false, fmt.Errorf("destination %s is a directory, not a file", cleanedDestPath)
	} else {
		// The destination must be a directory, not a file
		return "", false, fmt.Errorf("destination %s is a file, not a directory", cleanedDestPath)
	}
}
