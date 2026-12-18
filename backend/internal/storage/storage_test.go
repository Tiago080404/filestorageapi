package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRenameData(t *testing.T) {
	tmpDir := t.TempDir()
	thumbDir := t.TempDir()

	origThumbnailPath := thumbnailPath
	thumbnailPath = thumbDir
	defer func() { thumbnailPath = origThumbnailPath }()

	origMockDirPath := mockDirPath
	mockDirPath = ""
	defer func() { mockDirPath = origMockDirPath }()

	oldPath := filepath.Join(tmpDir, "old.JPG")
	newPath := filepath.Join("new.JPG")

	err := os.WriteFile(oldPath, []byte("data"), 0644)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(filepath.Join(thumbDir, "old.JPG"), []byte("thumb"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	err = RenameData(newPath, oldPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestMovefile(t *testing.T) {
	tmpDir := t.TempDir()

	origMockDirPath := mockDirPath
	mockDirPath = tmpDir
	defer func() { mockDirPath = origMockDirPath }()

	err := os.Mkdir(filepath.Join(tmpDir, "destFolder"), 0755)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(filepath.Join(tmpDir, "old.txt"), []byte("data"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	err = MoveFile("old.txt", "destFolder")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(tmpDir, "destFolder", "old.txt"))
	if err != nil {
		t.Fatal("could not read file", err)
	}
	if string(got) != "data" {
		t.Fatal("not same", string(got))
	}
}

func TestUploadFile(t *testing.T) {
	tmpDir := t.TempDir()

	origMockDirPath := mockDirPath
	mockDirPath = tmpDir
	defer func() { mockDirPath = origMockDirPath }()

	f, _ := os.CreateTemp(tmpDir, "mock")
	f.Close()
	f.Name() //delete afterwards

	/*
		 	var body bytes.Buffer
			w := multipart.NewWriter(&body)
			part, _ := w.CreateFormFile("file", "test.txt")
	*/
}
