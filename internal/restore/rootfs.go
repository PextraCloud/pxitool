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
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path"

	"github.com/PextraCloud/pxitool/internal/names"
	"github.com/PextraCloud/pxitool/internal/utils"
)

// restoreRootfsArgs returns the tar arguments for extracting a rootfs
// backup into destPath. The flags are the inverse of backup2's creation
// flags:
//   - -p: restore permissions;
//   - --numeric-owner: restore uid/gid numerically, as the backup stored
//     them, so the result is portable (no source-host name mapping);
//   - --acls, --xattrs, --xattrs-include=user.*,
//     --xattrs-include=security.capability: restore ACLs and the xattr
//     namespaces the backup captured.
func restoreRootfsArgs(backupPath, destPath string) []string {
	return utils.WithCommonTarFlags([]string{
		"-xf", backupPath,
		"-C", destPath,
		"--skip-old-files",
	})
}

// restoreRootfsVolume restores a rootfs tar backup (produced by
// backup2's tar of the rootfs directory) into destPath.
// If destPath exists, it is moved aside to a temporary name before the
// restore, and removed after the restore succeeds. If destPath does not
// exist, it is created.
// Returns the path to the restored rootfs (destPath).
func restoreRootfsVolume(backupPath, volumeID, destPath string) (string, error) {
	// Clean and validate backupPath
	var ok bool
	backupPath, ok = utils.IsFilesystemPath(backupPath)
	if !ok {
		return "", fmt.Errorf("rootfs: backup path is not a valid filesystem path: %s", backupPath)
	} else if fi, err := os.Stat(backupPath); err != nil {
		return "", fmt.Errorf("rootfs: failed to stat backup %s: %w", backupPath, err)
	} else if fi.IsDir() {
		// Avoid extracting a directory (e.g. a staging dir) as a backup
		return "", fmt.Errorf("rootfs: backup %s is a directory, not a tar file", backupPath)
	}

	// Clean and validate destPath
	destPath, ok = utils.IsFilesystemPath(destPath)
	if !ok {
		return "", fmt.Errorf("rootfs: destination path is not a valid filesystem path: %s", destPath)
	} else if fi, err := os.Stat(destPath); err != nil {
		return "", fmt.Errorf("rootfs: failed to stat destination %s: %w", destPath, err)
	} else if !fi.IsDir() {
		// Avoid overwriting a non-directory (e.g. file, symlink, block device)
		return "", fmt.Errorf("rootfs: destination %s is not a directory", destPath)
	}

	stagingDir := path.Join(destPath, names.UniqueSnapshotName("restore", 32))
	if err := os.MkdirAll(stagingDir, 0750); err != nil {
		return "", fmt.Errorf("rootfs: failed to create staging dir %s: %w", stagingDir, err)
	}
	// Clean up staging dir on exit (best-effort)
	defer os.RemoveAll(stagingDir)

	// Extract the backup tar into the staging directory
	args := restoreRootfsArgs(backupPath, stagingDir)
	cmd := exec.Command("tar", args...)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()

	if err != nil {
		if cmd.ProcessState == nil {
			// Unexpected error, return
			return "", fmt.Errorf("rootfs: tar failed: %w", err)
		}

		exitCode := cmd.ProcessState.ExitCode()
		if exitCode >= 2 {
			// Fatal tar failure: the staging tree is incomplete, cannot proceed with swap.
			return "", fmt.Errorf("rootfs: tar failed: %w", err)
		}
		// tar exit 1 is non-fatal (see tar(1)): e.g. permission warnings on extract. Proceed with swap.
	}

	if _, err := os.Stat(destPath); os.IsNotExist(err) {
		// Destination does not exist, just rename staging to destPath without a swap
		if err := utils.Rename(stagingDir, destPath); err != nil {
			return "", fmt.Errorf("rootfs: failed to move staging %s to destination %s: %w", stagingDir, destPath, err)
		}
		return destPath, nil
	}

	// Destination exists, move it aside to a temporary name before renaming the staging tree into place.
	oldPath := path.Join(destPath, names.UniqueSnapshotName("old", 32))
	if err := utils.Rename(destPath, oldPath); err != nil {
		return "", fmt.Errorf("rootfs: failed to move existing destination %s aside: %w", destPath, err)
	}

	// Rename staging tree into place
	if err := utils.Rename(stagingDir, destPath); err != nil {
		// Rollback: attempt to restore the old tree back into place
		if restoreErr := utils.Rename(oldPath, destPath); restoreErr != nil {
			return "", fmt.Errorf("rootfs: failed to replace %s with %s: %v; additionally failed to restore old tree from %s: %v", destPath, stagingDir, err, oldPath, restoreErr)
		}
		return "", fmt.Errorf("rootfs: failed to replace %s: %w", destPath, err)
	}

	// Remove the old tree (best-effort)
	os.RemoveAll(oldPath)
	return destPath, nil
}
