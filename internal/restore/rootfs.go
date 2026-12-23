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
	var err error
	backupPath, err = checkBackupPath(backupPath, false)
	if err != nil {
		return "", fmt.Errorf("rootfs: %w", err)
	}

	var destPathExists bool
	destPath, destPathExists, err = checkDestPath(destPath, true)
	if err != nil {
		return "", fmt.Errorf("rootfs: %w", err)
	}
	destSiblingDir := path.Dir(destPath)

	stagingDir := path.Join(destSiblingDir, names.UniqueSnapshotName("restore", 32))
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
	err = cmd.Run()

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

	if !destPathExists {
		// Destination does not exist, just rename staging to destPath without a swap
		if err := utils.Rename(stagingDir, destPath); err != nil {
			return "", fmt.Errorf("rootfs: failed to move staging %s to destination %s: %w", stagingDir, destPath, err)
		}
		return destPath, nil
	}

	// Destination exists, move it aside to a sibling directory before renaming the staging tree into place.
	oldPath := path.Join(destSiblingDir, names.UniqueSnapshotName("old", 32))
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
