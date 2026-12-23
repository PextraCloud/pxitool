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

// COMMON_TAR_FLAGS defines the common tar flags used for both backup and restore operations.
var COMMON_TAR_FLAGS = []string{
	// Stay on the rootfs, do not archive /proc, /sys, /dev, etc.
	"--one-file-system",
	// Preserve permissions, sparse files, numeric owner, and ACLs
	"-p", "--sparse", "--numeric-owner", "--acls",
	// Preserve user.* and security.capability xattrs (file capabilities)
	"--xattrs", "--xattrs-include=user.*", "--xattrs-include=security.capability",
	// Ignore "file changed as we read it", "file ignored", and "xattr write failed" warnings on a live rootfs
	"--warning=no-file-changed", "--warning=no-file-ignored", "--warning=no-xattr-write",
}

// WithCommonTarFlags prepends the common tar flags to the provided args and returns the combined slice.
func WithCommonTarFlags(args []string) []string {
	res := make([]string, 0, len(COMMON_TAR_FLAGS)+len(args))
	res = append(res, COMMON_TAR_FLAGS...)
	res = append(res, args...)
	return res
}
