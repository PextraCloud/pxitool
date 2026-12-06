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
package cli

import (
	"fmt"
	"os"
	"strings"
)

// resolveEncryptionKey resolves the encryption key from either a direct key value or a file containing the key. The two
// are mutually exclusive. Trailing whitespace/newlines are trimmed when reading from a file.
func resolveEncryptionKey(key, keyFile string) (string, error) {
	if key != "" && keyFile != "" {
		// Shouldn't happen due to cobra's mutual exclusion
		return "", fmt.Errorf("--key and --key-file are mutually exclusive")
	}
	if keyFile != "" {
		b, err := os.ReadFile(keyFile)
		if err != nil {
			return "", fmt.Errorf("failed to read key file: %v", err)
		}
		return strings.TrimSpace(string(b)), nil
	}
	return key, nil
}
