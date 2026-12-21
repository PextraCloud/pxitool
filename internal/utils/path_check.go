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
	"path"
	"syscall"
)

// IsFilesystemPath reports whether p is a valid filesystem path.
// Also returns the cleaned path if valid.
func IsFilesystemPath(p string) (string, bool) {
	p = path.Clean(p)
	if p == "." || p == "/" {
		// Empty or root paths not allowed
		return "", false
	} else if !path.IsAbs(p) {
		// Relative paths not allowed
		return "", false
	} else if len(p) > syscall.PathMax {
		// Path too long
		return "", false
	}
	return p, true
}
