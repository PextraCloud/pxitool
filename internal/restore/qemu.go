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
// If qemu-img exits with code 63, it means that the image format does not support checks. This will not return an error.
// See qemu-img(1).
func checkQEMUImage(imagePath string) error {
	cmd := exec.Command("qemu-img", "check", "-r", "all", imagePath)
	if output, err := cmd.CombinedOutput(); err != nil {
		processState, ok := err.(*exec.ExitError)
		if ok && processState.ExitCode() == 63 {
			return nil
		}

		return fmt.Errorf("qemu: failed to check image %s: %w\nOutput:\n%s", imagePath, err, string(output))
	}
	return nil
}

// restoreQEMUVolume restores a QEMU image backup to destPath.
func restoreQEMUVolume(backupPath, volumeID, destPath string) (string, error) {
	var err error
	backupPath, err = checkBackupPath(backupPath, false)
	if err != nil {
		return "", fmt.Errorf("qemu: %w", err)
	}

	var destPathExists bool
	destPath, destPathExists, err = checkDestPath(destPath, false)
	if err != nil {
		return "", fmt.Errorf("qemu: %w", err)
	}

	if !destPathExists {
		// Destination does not exist, just rename the backup to the destination path
		if err := utils.Rename(backupPath, destPath); err != nil {
			return "", fmt.Errorf("qemu: failed to move backup %s to destination %s: %w", backupPath, destPath, err)
		}
		return destPath, nil
	}
	destSiblingDir := path.Dir(destPath)

	// Destination exists, move it aside to a temporary name before the restore, and remove it after the restore succeeds
	oldPath := path.Join(destSiblingDir, names.UniqueSnapshotName("old", 32))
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
