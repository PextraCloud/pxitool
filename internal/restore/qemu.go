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
	"os/exec"
	"path"

	"github.com/PextraCloud/pxitool/internal/names"
	"github.com/PextraCloud/pxitool/internal/utils"
)

// checkQEMUImage checks the integrity of a QEMU image using qemu-img, repairing it if necessary. Returns an error if
// the image is invalid and cannot be repaired.
func checkQEMUImage(imagePath string) error {
	cmd := exec.Command("qemu-img", "check", "-r", "all", imagePath)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("qemu: failed to check image %s: %w\nOutput:\n%s", imagePath, err, string(output))
	}
	return nil
}

// restoreQEMUVolume restores a QEMU image backup to destPath.
func restoreQEMUVolume(backupPath, volumeID, destPath string) (string, error) {
	var ok bool
	backupPath, ok = utils.IsFilesystemPath(backupPath)
	if !ok {
		return "", fmt.Errorf("qemu: backup path is not a valid filesystem path: %s", backupPath)
	} else if fi, err := os.Stat(backupPath); err != nil {
		return "", fmt.Errorf("qemu: failed to stat backup %s: %w", backupPath, err)
	} else if fi.IsDir() {
		// The backup must be a file, not a directory
		return "", fmt.Errorf("qemu: backup %s is a directory, not a file", backupPath)
	}

	destPath, ok = utils.IsFilesystemPath(destPath)
	if !ok {
		return "", fmt.Errorf("qemu: destination path is not a valid filesystem path: %s", destPath)
	} else if fi, err := os.Stat(destPath); err != nil {
		return "", fmt.Errorf("qemu: failed to stat destination %s: %w", destPath, err)
	} else if fi.IsDir() {
		// Avoid overwriting a directory as a destination
		return "", fmt.Errorf("qemu: destination %s is a directory, not a file", destPath)
	}

	if _, err := os.Stat(destPath); os.IsNotExist(err) {
		// Destination does not exist, just rename the backup to the destination path
		if err := utils.Rename(backupPath, destPath); err != nil {
			return "", fmt.Errorf("qemu: failed to move backup %s to destination %s: %w", backupPath, destPath, err)
		}
		return destPath, nil
	}

	// Destination exists, move it aside to a temporary name before the restore, and remove it after the restore succeeds
	oldPath := path.Join(path.Dir(destPath), names.UniqueSnapshotName("old", 32))
	if err := utils.Rename(destPath, oldPath); err != nil {
		return "", fmt.Errorf("qemu: failed to move existing destination %s to temporary path %s: %w", destPath, oldPath, err)
	}

	// Rename the backup to the destination path
	if err := utils.Rename(backupPath, destPath); err != nil {
		// Rollback: move the old destination back to its original path
		if rollbackErr := utils.Rename(oldPath, destPath); rollbackErr != nil {
			return "", fmt.Errorf("qemu: failed to move backup %s to destination %s: %v; rollback failed: %v", backupPath, destPath, err, rollbackErr)
		}
		return "", fmt.Errorf("qemu: failed to move backup %s to destination %s: %w", backupPath, destPath, err)
	}

	if err := checkQEMUImage(destPath); err != nil {
		// Rollback: move the old destination back to its original path
		if rollbackErr := utils.Rename(oldPath, destPath); rollbackErr != nil {
			return "", fmt.Errorf("qemu: restored image %s is invalid: %v; rollback failed: %v", destPath, err, rollbackErr)
		}
		return "", fmt.Errorf("qemu: restored image %s is invalid: %w", destPath, err)
	}

	// Remove the old destination (best-effort)
	os.Remove(oldPath)
	return destPath, nil
}
