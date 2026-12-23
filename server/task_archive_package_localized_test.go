package server

import (
	"os"
	"path/filepath"
	"testing"
)

// Regression guard test keeping the archive package deletion preparation error message in
// task_archive_package.go in Korean. Korean detection reuses F3a's assertKoreanError (Hangul
// present, zero Chinese Han). Fails if someone reverts this literal to Chinese.
//
// Call graph decision (see the errArchiveStagedAndOriginalCoexist constant comment): this error is
// stored in the task_archives.error column by FailTaskArchiveJob from the background archive worker
// runOneTaskArchiveJob (task_archives.go:102), and displayed directly on screen as {archive.error}
// by the TaskArchivesPanel in tasks/page.tsx — user-facing only (zero actool or planner feedback).
// Sibling errors on the same propagation path (archiveTask·validateArchivePath) are already Korean,
// so this translation is consistent with them.
//
// stageTaskArchivePackageDelete is a pure file function that never touches the DB, so on this host
// without a DB the original file and the delete temp file (.deleting-N) can be created at the same
// time to drive the real contradiction branch.
func TestTaskArchiveStagedAndOriginalCoexistErrorLocalized(t *testing.T) {
	dataDir := t.TempDir()
	archivePath := taskArchivePath(dataDir, 21, "42")
	if err := os.MkdirAll(filepath.Dir(archivePath), archiveDirMode); err != nil {
		t.Fatal(err)
	}
	// Create the contradictory state where both the original archive package and the delete temp file exist.
	if err := os.WriteFile(archivePath, []byte("original"), archiveFileMode); err != nil {
		t.Fatal(err)
	}
	staged := archivePath + ".deleting-21"
	if err := os.WriteFile(staged, []byte("archive"), archiveFileMode); err != nil {
		t.Fatal(err)
	}
	_, moved, err := stageTaskArchivePackageDelete(archivePath, 21)
	if err == nil {
		t.Fatalf("원본과 삭제 임시 파일이 공존하면 오류가 반환되어야 합니다 (moved=%v)", moved)
	}
	if moved {
		t.Fatal("공존 모순 상태에서는 moved 가 true 가 되어서는 안 됩니다")
	}
	assertKoreanError(t, "staged_and_original_coexist", err.Error())
}
