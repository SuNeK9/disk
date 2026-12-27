package scan

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/shootercheng/disk/v3/internal/scan"
	"github.com/shootercheng/disk/v3/internal/usage"
)

func TestParallelScan(t *testing.T) {
	rootDir := t.TempDir()
	subDir := filepath.Join(rootDir, "subdir")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("Failed to create subdirectory: %v", err)
	}
	err := createFile(subDir)
	if err != nil {
		t.Fatalf("Failed to create file: %v", err)
	}

	subDir1 := filepath.Join(subDir, "subdir1")
	if err := os.MkdirAll(subDir1, 0755); err != nil {
		t.Fatalf("Failed to create subdirectory: %v", err)
	}
	err = createFile(subDir1)
	if err != nil {
		t.Fatalf("Failed to create file: %v", err)
	}

	subDir2 := filepath.Join(subDir, "subdir2")
	if err := os.MkdirAll(subDir2, 0755); err != nil {
		t.Fatalf("Failed to create subdirectory: %v", err)
	}
	err = createFile(subDir2)
	if err != nil {
		t.Fatalf("Failed to create file: %v", err)
	}

	sc := scan.NewScanner(1, nil, &usage.LogicalUsage{})
	ps := scan.NewParallelScanner(2, sc)
	subDir1Size := ps.Scan(subDir1).GetSize()
	if subDir1Size != 3 {
		t.Fatalf("excepted dir size 3 actual size %d", subDir1Size)
	}
	t.Log("subDir1 test has been completed.")
	subDir2Size := ps.Scan(subDir2).GetSize()
	if subDir2Size != 3 {
		t.Fatalf("excepted dir size 3 actual size %d", subDir2Size)
	}
	t.Log("subDir2 test has been completed.")
	subDirSize := ps.Scan(subDir).GetSize()
	if subDirSize != 9 {
		t.Fatalf("excepted dir size 9 actual size %d", subDirSize)
	}
	t.Log("subDir test has been completed.")
	rootDirSize := ps.Scan(rootDir).GetSize()
	if rootDirSize != 9 {
		t.Fatalf("excepted dir size 9 actual size %d", rootDirSize)
	}
}

func createFile(path string) error {
	for i := range 3 {
		filePath := filepath.Join(path, fmt.Sprintf("%d", i))
		err := os.WriteFile(filePath, []byte("s"), 0644)
		if err != nil {
			return err
		}
	}
	return nil
}
