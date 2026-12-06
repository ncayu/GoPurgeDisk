package scanner

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestScanDuplicatesThreeStageFunnel(t *testing.T) {
	dir := t.TempDir()

	// 构造 2 份完全相同的 16KB 文件
	dupContent := bytes.Repeat([]byte("GOPURGEDISK-DUP-"), 1024) // 16KB
	// 构造 1 份同大小 (16KB) 但中间内容不同的文件，验证阶段三 SHA-256 精确区分
	sameEdgeDiffMid := make([]byte, len(dupContent))
	copy(sameEdgeDiffMid, dupContent)
	sameEdgeDiffMid[len(sameEdgeDiffMid)/2] ^= 0xFF
	// 构造 1 份不同大小的文件
	uniqueContent := []byte("unique-small-file")

	f1 := filepath.Join(dir, "a.bin")
	f2 := filepath.Join(dir, "sub", "b.bin")
	f3 := filepath.Join(dir, "c.bin")
	f4 := filepath.Join(dir, "d.bin")

	if err := os.MkdirAll(filepath.Dir(f2), 0o755); err != nil {
		t.Fatal(err)
	}
	for path, data := range map[string][]byte{
		f1: dupContent,
		f2: dupContent,
		f3: sameEdgeDiffMid,
		f4: uniqueContent,
	} {
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	groups, err := ScanDuplicates(context.Background(), "test-dup", dir, 1024, nil)
	if err != nil {
		t.Fatalf("ScanDuplicates failed: %v", err)
	}
	if len(groups) != 1 {
		t.Fatalf("expected 1 duplicate group, got %d", len(groups))
	}
	if groups[0].Count != 2 {
		t.Fatalf("expected 2 files in duplicate group, got %d", groups[0].Count)
	}
	if groups[0].ReclaimableBytes != uint64(len(dupContent)) {
		t.Fatalf("expected reclaimable=%d, got %d", len(dupContent), groups[0].ReclaimableBytes)
	}
}

func TestAnalyzeDiskAndLargeFiles(t *testing.T) {
	dir := t.TempDir()
	bigData := make([]byte, 20*1024)
	smallData := make([]byte, 2*1024)

	if err := os.WriteFile(filepath.Join(dir, "big.mp4"), bigData, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "small.txt"), smallData, 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := AnalyzeDisk(context.Background(), "test-tree", dir, nil)
	if err != nil {
		t.Fatalf("AnalyzeDisk failed: %v", err)
	}
	if res.Root.Size != uint64(len(bigData)+len(smallData)) {
		t.Fatalf("expected tree size %d, got %d", len(bigData)+len(smallData), res.Root.Size)
	}
	if res.TotalFiles != 2 {
		t.Fatalf("expected 2 files, got %d", res.TotalFiles)
	}
	if len(res.TopFiles) != 2 || res.TopFiles[0].Name != "big.mp4" || res.TopFiles[1].Name != "small.txt" {
		t.Fatalf("expected TopFiles sorted by size desc, got %+v", res.TopFiles)
	}
	if len(res.ExtStats) != 2 || res.ExtStats[0].Ext != ".mp4" {
		t.Fatalf("expected ExtStats sorted by size desc, got %+v", res.ExtStats)
	}

	largeItems, err := ScanLargeFiles(context.Background(), "test-large", dir, 10*1024, nil)
	if err != nil {
		t.Fatalf("ScanLargeFiles failed: %v", err)
	}
	if len(largeItems) != 1 || largeItems[0].Name != "big.mp4" || largeItems[0].Category != "video" {
		t.Fatalf("unexpected large files result: %+v", largeItems)
	}
}
