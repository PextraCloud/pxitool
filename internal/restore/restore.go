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

	"github.com/PextraCloud/pxitool/pkg/pxi"
)

// RestoreVolume restores a volume from the specified backup file to the destination path.
func RestoreVolume(backupPath string, volume pxi.InstanceVolume, destPath string) (string, error) {
	volumeID := volume.Id
	switch volume.Type {
	case pxi.VolumeTypeDirectory:
		return restoreQEMUVolume(backupPath, volumeID, destPath)
	case pxi.VolumeTypeLVM:
		// TODO return restoreLVMVolume(backupPath, volumeID, destPath)
	case pxi.VolumeTypeZFS:
		return restoreZFSVolume(backupPath, volumeID, destPath)
	case pxi.VolumeTypeRBD:
		// TODO return restoreRBDVolume(backupPath, volumeID, destPath)
	case pxi.VolumeTypeRootfs:
		return restoreRootfsVolume(backupPath, volumeID, destPath)
	default:
		return "", fmt.Errorf("unsupported volume type: %s", volume.Type)
	}

	return "", fmt.Errorf("unsupported volume type: %s", volume.Type)
}
