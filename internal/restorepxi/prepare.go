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
package restorepxi

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/PextraCloud/pxitool/pkg/pxi"
)

func createWorkingDirectory() (string, error) {
	dir, err := os.MkdirTemp("", "pxi-restore-*")
	if err != nil {
		return "", err
	}
	return dir, nil
}

func writeInstanceConfig(instance pxi.Instance, path string) error {
	if err := instance.Valid(); err != nil {
		return fmt.Errorf("invalid instance config %+v: %w", instance, err)
	}
	if path == "" {
		// No path provided, skip writing the config file
		return nil
	}

	configBytes, err := json.MarshalIndent(instance, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal instance config to JSON: %w", err)
	}
	if err := os.WriteFile(path, configBytes, 0640); err != nil {
		return fmt.Errorf("failed to write instance config to %s: %w", path, err)
	}
	return nil
}

// prepareRestorePXI prepares the PXI by creating a working directory and writing the instance config to the specified
// configOutputPath.
//
// The working directory is not automatically cleaned up; the caller is responsible for removing it after use.
func prepareRestorePXI(instance pxi.Instance, configOutputPath string) (string, error) {
	// Write instance config
	if err := writeInstanceConfig(instance, configOutputPath); err != nil {
		return "", fmt.Errorf("failed to write instance config: %w", err)
	}

	// Create working directory
	workingDirectory, err := createWorkingDirectory()
	if err != nil {
		return "", err
	}

	return workingDirectory, nil
}
