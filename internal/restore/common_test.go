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
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckBackupPath(t *testing.T) {
	tmp := t.TempDir()

	// Create fixtures
	filePath := filepath.Join(tmp, "backup.tar")
	if err := os.WriteFile(filePath, []byte("data"), 0o644); err != nil {
		t.Fatalf("failed to create fixture file: %v", err)
	}
	dirPath := filepath.Join(tmp, "backupdir")
	if err := os.Mkdir(dirPath, 0o755); err != nil {
		t.Fatalf("failed to create fixture dir: %v", err)
	}
	// A regular file used as a parent, to trigger stat errors (ENOTDIR)
	blockerPath := filepath.Join(tmp, "blocker")
	if err := os.WriteFile(blockerPath, []byte("x"), 0o644); err != nil {
		t.Fatalf("failed to create fixture file: %v", err)
	}

	tests := []struct {
		name       string
		backupPath string
		requireDir bool
		wantPath   string
		wantErr    string // substring expected in error, "" means no error expected
	}{
		{
			name:       "valid file, file expected",
			backupPath: filePath,
			requireDir: false,
			wantPath:   filePath,
			wantErr:    "",
		},
		{
			name:       "valid dir, dir expected",
			backupPath: dirPath,
			requireDir: true,
			wantPath:   dirPath,
			wantErr:    "",
		},
		{
			name:       "valid path cleaned",
			backupPath: dirPath + "/./sub/../",
			requireDir: true,
			wantPath:   dirPath,
			wantErr:    "",
		},
		{
			name:       "file when dir expected",
			backupPath: filePath,
			requireDir: true,
			wantErr:    "is a file, not a directory",
		},
		{
			name:       "dir when file expected",
			backupPath: dirPath,
			requireDir: false,
			wantErr:    "is a directory, not a file",
		},
		{
			name:       "missing backup",
			backupPath: filepath.Join(tmp, "does-not-exist"),
			requireDir: false,
			wantErr:    "failed to stat backup",
		},
		{
			name:       "stat error under a regular file",
			backupPath: filepath.Join(blockerPath, "child"),
			requireDir: false,
			wantErr:    "failed to stat backup",
		},
		{
			name:       "empty path",
			backupPath: "",
			requireDir: false,
			wantErr:    "not a valid filesystem path",
		},
		{
			name:       "relative path",
			backupPath: "relative/path",
			requireDir: false,
			wantErr:    "not a valid filesystem path",
		},
		{
			name:       "dot path",
			backupPath: ".",
			requireDir: false,
			wantErr:    "not a valid filesystem path",
		},
		{
			name:       "root path",
			backupPath: "/",
			requireDir: false,
			wantErr:    "not a valid filesystem path",
		},
		{
			name:       "path too long",
			backupPath: "/" + strings.Repeat("a", 5000),
			requireDir: false,
			wantErr:    "not a valid filesystem path",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotPath, err := checkBackupPath(tt.backupPath, tt.requireDir)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("checkBackupPath(%q, %v) error = %v, want nil", tt.backupPath, tt.requireDir, err)
				}
				if gotPath != tt.wantPath {
					t.Errorf("checkBackupPath(%q, %v) path = %q, want %q", tt.backupPath, tt.requireDir, gotPath, tt.wantPath)
				}
			} else {
				if err == nil {
					t.Fatalf("checkBackupPath(%q, %v) error = nil, want error containing %q", tt.backupPath, tt.requireDir, tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("checkBackupPath(%q, %v) error = %q, want it to contain %q", tt.backupPath, tt.requireDir, err.Error(), tt.wantErr)
				}
				if gotPath != "" {
					t.Errorf("checkBackupPath(%q, %v) path = %q, want empty on error", tt.backupPath, tt.requireDir, gotPath)
				}
			}
		})
	}
}

func TestCheckBackupPathInvalidPathInError(t *testing.T) {
	invalid := "relative/path"
	_, err := checkBackupPath(invalid, false)
	if err == nil {
		t.Fatalf("checkBackupPath(%q, false) error = nil, want error", invalid)
	}
	if !strings.Contains(err.Error(), invalid) {
		t.Errorf("error = %q, want it to contain the original path %q", err.Error(), invalid)
	}
}

func TestCheckDestPath(t *testing.T) {
	tmp := t.TempDir()

	// Create fixtures
	filePath := filepath.Join(tmp, "dest.img")
	if err := os.WriteFile(filePath, []byte("data"), 0o644); err != nil {
		t.Fatalf("failed to create fixture file: %v", err)
	}
	dirPath := filepath.Join(tmp, "destdir")
	if err := os.Mkdir(dirPath, 0o755); err != nil {
		t.Fatalf("failed to create fixture dir: %v", err)
	}
	// A regular file used as a parent, to trigger stat errors (ENOTDIR)
	blockerPath := filepath.Join(tmp, "blocker")
	if err := os.WriteFile(blockerPath, []byte("x"), 0o644); err != nil {
		t.Fatalf("failed to create fixture file: %v", err)
	}
	// A dangling symlink: os.Stat follows it and reports NotExist
	danglingLink := filepath.Join(tmp, "dangling")
	if err := os.Symlink(filepath.Join(tmp, "no-such-target"), danglingLink); err != nil {
		t.Fatalf("failed to create dangling symlink: %v", err)
	}

	tests := []struct {
		name       string
		destPath   string
		requireDir bool
		wantPath   string
		wantExists bool
		wantErr    string // substring expected in error, "" means no error expected
	}{
		{
			name:       "missing destination",
			destPath:   filepath.Join(tmp, "new-dest"),
			requireDir: true,
			wantPath:   filepath.Join(tmp, "new-dest"),
			wantExists: false,
			wantErr:    "",
		},
		{
			name:       "missing destination, requireDir false",
			destPath:   filepath.Join(tmp, "new-dest-2"),
			requireDir: false,
			wantPath:   filepath.Join(tmp, "new-dest-2"),
			wantExists: false,
			wantErr:    "",
		},
		{
			name:       "missing destination path cleaned",
			destPath:   filepath.Join(tmp, "sub/../new-dest-3"),
			requireDir: true,
			wantPath:   path.Join(tmp, "new-dest-3"),
			wantExists: false,
			wantErr:    "",
		},
		{
			name:       "dangling symlink treated as missing",
			destPath:   danglingLink,
			requireDir: true,
			wantPath:   danglingLink,
			wantExists: false,
			wantErr:    "",
		},
		{
			name:       "existing file, file expected",
			destPath:   filePath,
			requireDir: false,
			wantPath:   filePath,
			wantExists: true,
			wantErr:    "",
		},
		{
			name:       "existing dir, dir expected",
			destPath:   dirPath,
			requireDir: true,
			wantPath:   dirPath,
			wantExists: true,
			wantErr:    "",
		},
		{
			name:       "existing file path cleaned",
			destPath:   filePath + "/./",
			requireDir: false,
			wantPath:   filePath,
			wantExists: true,
			wantErr:    "",
		},
		{
			name:       "file when dir expected",
			destPath:   filePath,
			requireDir: true,
			wantErr:    "is a file, not a directory",
		},
		{
			name:       "dir when file expected",
			destPath:   dirPath,
			requireDir: false,
			wantErr:    "is a directory, not a file",
		},
		{
			name:     "stat error under a regular file",
			destPath: filepath.Join(blockerPath, "child"),
			wantErr:  "failed to stat destination",
		},
		{
			name:     "empty path",
			destPath: "",
			wantErr:  "not a valid filesystem path",
		},
		{
			name:     "relative path",
			destPath: "relative/path",
			wantErr:  "not a valid filesystem path",
		},
		{
			name:     "dot path",
			destPath: ".",
			wantErr:  "not a valid filesystem path",
		},
		{
			name:     "root path",
			destPath: "/",
			wantErr:  "not a valid filesystem path",
		},
		{
			name:     "path too long",
			destPath: "/" + strings.Repeat("a", 5000),
			wantErr:  "not a valid filesystem path",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotPath, gotExists, err := checkDestPath(tt.destPath, tt.requireDir)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("checkDestPath(%q, %v) error = %v, want nil", tt.destPath, tt.requireDir, err)
				}
				if gotPath != tt.wantPath {
					t.Errorf("checkDestPath(%q, %v) path = %q, want %q", tt.destPath, tt.requireDir, gotPath, tt.wantPath)
				}
				if gotExists != tt.wantExists {
					t.Errorf("checkDestPath(%q, %v) exists = %v, want %v", tt.destPath, tt.requireDir, gotExists, tt.wantExists)
				}
			} else {
				if err == nil {
					t.Fatalf("checkDestPath(%q, %v) error = nil, want error containing %q", tt.destPath, tt.requireDir, tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("checkDestPath(%q, %v) error = %q, want it to contain %q", tt.destPath, tt.requireDir, err.Error(), tt.wantErr)
				}
				if gotPath != "" {
					t.Errorf("checkDestPath(%q, %v) path = %q, want empty on error", tt.destPath, tt.requireDir, gotPath)
				}
				if gotExists {
					t.Errorf("checkDestPath(%q, %v) exists = true, want false on error", tt.destPath, tt.requireDir)
				}
			}
		})
	}
}

func TestCheckDestPathInvalidPathInError(t *testing.T) {
	invalid := "relative/path"
	_, _, err := checkDestPath(invalid, false)
	if err == nil {
		t.Fatalf("checkDestPath(%q, false) error = nil, want error", invalid)
	}
	if !strings.Contains(err.Error(), invalid) {
		t.Errorf("error = %q, want it to contain the original path %q", err.Error(), invalid)
	}
}
