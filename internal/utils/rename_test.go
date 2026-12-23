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
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// writeFile creates a file at path with the given contents, failing the test on error.
func writeFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("failed to write %s: %v", path, err)
	}
}

// assertFileContents fails the test unless the file at path has the expected contents.
func assertFileContents(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read %s: %v", path, err)
	}
	if string(got) != want {
		t.Errorf("file %s contents = %q, want %q", path, got, want)
	}
}

// mountTmpfs mounts a fresh tmpfs at dir, skipping the test if mounting is not permitted. Pass extra mount
// options (e.g. "size=8192") to restrict the filesystem. Unmounting is registered as cleanup.
func mountTmpfs(t *testing.T, dir string, options ...string) {
	t.Helper()
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatalf("failed to create mount point: %v", err)
	}
	args := []string{"-t", "tmpfs"}
	if len(options) > 0 {
		args = append(args, "-o", strings.Join(options, ","))
	}
	args = append(args, "none", dir)
	if out, err := exec.Command("mount", args...).CombinedOutput(); err != nil {
		t.Skipf("cannot mount tmpfs: %v: %s", err, out)
	}
	t.Cleanup(func() {
		if out, err := exec.Command("umount", dir).CombinedOutput(); err != nil {
			t.Errorf("failed to unmount %s: %v: %s", dir, err, out)
		}
	})
}

// makeTree creates a representative source tree under src:
//
//	src/            (0o700)
//	src/file        (0o600, "payload")
//	src/sub/        (0o700)
//	src/sub/nested  (0o600, "deep")
//	src/link        -> file
func makeTree(t *testing.T, src string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(src, "sub"), 0o700); err != nil {
		t.Fatalf("failed to create directories: %v", err)
	}
	writeFile(t, filepath.Join(src, "file"), "payload")
	if err := os.Chmod(filepath.Join(src, "file"), 0o600); err != nil {
		t.Fatalf("failed to chmod: %v", err)
	}
	writeFile(t, filepath.Join(src, "sub", "nested"), "deep")
	if err := os.Chmod(filepath.Join(src, "sub", "nested"), 0o600); err != nil {
		t.Fatalf("failed to chmod: %v", err)
	}
	if err := os.Symlink("file", filepath.Join(src, "link")); err != nil {
		t.Fatalf("failed to create symlink: %v", err)
	}
}

// assertTree verifies that dest mirrors the tree layout created by makeTree.
func assertTree(t *testing.T, dest string) {
	t.Helper()
	assertFileContents(t, filepath.Join(dest, "file"), "payload")
	assertFileContents(t, filepath.Join(dest, "sub", "nested"), "deep")

	info, err := os.Lstat(filepath.Join(dest, "file"))
	if err != nil {
		t.Fatalf("failed to stat copied file: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("copied file mode = %v, want 0600", info.Mode().Perm())
	}
	dirInfo, err := os.Lstat(dest)
	if err != nil {
		t.Fatalf("failed to stat copied directory: %v", err)
	}
	if !dirInfo.IsDir() {
		t.Errorf("copied dest is not a directory: %v", dirInfo.Mode())
	}

	link, err := os.Readlink(filepath.Join(dest, "link"))
	if err != nil {
		t.Fatalf("failed to read copied symlink: %v", err)
	}
	if link != "file" {
		t.Errorf("copied symlink target = %q, want %q", link, "file")
	}
}

// assertGone fails the test unless path no longer exists.
func assertGone(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("%s still exists: %v", path, err)
	}
}

func TestRename(t *testing.T) {
	t.Run("same filesystem file", func(t *testing.T) {
		dir := t.TempDir()
		src := filepath.Join(dir, "src")
		dest := filepath.Join(dir, "dest")
		writeFile(t, src, "payload")

		if err := Rename(src, dest); err != nil {
			t.Fatalf("Rename() error = %v", err)
		}
		assertFileContents(t, dest, "payload")
		assertGone(t, src)
	})

	t.Run("same filesystem directory", func(t *testing.T) {
		dir := t.TempDir()
		src := filepath.Join(dir, "src")
		makeTree(t, src)
		dest := filepath.Join(dir, "dest")

		if err := Rename(src, dest); err != nil {
			t.Fatalf("Rename() error = %v", err)
		}
		assertTree(t, dest)
		assertGone(t, src)
	})

	t.Run("source missing", func(t *testing.T) {
		dir := t.TempDir()
		err := Rename(filepath.Join(dir, "missing"), filepath.Join(dir, "dest"))
		if !errors.Is(err, os.ErrNotExist) {
			t.Errorf("Rename() error = %v, want os.ErrNotExist", err)
		}
	})

	t.Run("cross-device file falls back to copy", func(t *testing.T) {
		dir := t.TempDir()
		mount := filepath.Join(dir, "mnt")
		mountTmpfs(t, mount)

		src := filepath.Join(dir, "src")
		writeFile(t, src, "payload")
		dest := filepath.Join(mount, "dest")

		if err := Rename(src, dest); err != nil {
			t.Fatalf("Rename() error = %v", err)
		}
		assertFileContents(t, dest, "payload")
		assertGone(t, src)
	})

	t.Run("cross-device directory falls back to recursive copy", func(t *testing.T) {
		dir := t.TempDir()
		mount := filepath.Join(dir, "mnt")
		mountTmpfs(t, mount)

		src := filepath.Join(dir, "src")
		makeTree(t, src)
		dest := filepath.Join(mount, "dest")

		if err := Rename(src, dest); err != nil {
			t.Fatalf("Rename() error = %v", err)
		}
		assertTree(t, dest)
		assertGone(t, src)
	})

	t.Run("cross-device copy failure leaves source intact", func(t *testing.T) {
		dir := t.TempDir()
		mount := filepath.Join(dir, "mnt")
		// A tmpfs too small to hold the source file makes the cp fail with ENOSPC.
		mountTmpfs(t, mount, "size=8192")

		src := filepath.Join(dir, "src")
		if err := os.WriteFile(src, make([]byte, 64*1024), 0o644); err != nil {
			t.Fatalf("failed to write source: %v", err)
		}
		dest := filepath.Join(mount, "dest")

		err := Rename(src, dest)
		if err == nil {
			t.Fatal("Rename() error = nil, want error")
		}
		if !strings.Contains(err.Error(), "failed to copy") {
			t.Errorf("Rename() error = %v, want it to report the failed copy", err)
		}
		// Source must be left untouched when the copy fails.
		if _, err := os.Lstat(src); err != nil {
			t.Errorf("source was removed despite copy failure: %v", err)
		}
	})
}
