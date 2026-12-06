package search

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"GoPurgeDisk/internal/model"
)

func TestIndexerBuildAndSearch(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "k8s-tools")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{
		filepath.Join(sub, "k8s管理工具.mp4"):   make([]byte, 4096),
		filepath.Join(sub, "网络运维工具箱.zip"): make([]byte, 2048),
		filepath.Join(dir, "demo.tmp"):       make([]byte, 512),
	}
	for p, b := range files {
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	idx := &Indexer{}
	status, err := idx.BuildIndex(context.Background(), []string{dir}, nil)
	if err != nil {
		t.Fatalf("BuildIndex failed: %v", err)
	}
	if !status.Indexed || status.TotalFiles != 3 || status.TotalDirs != 1 {
		t.Fatalf("unexpected status: %+v", status)
	}

	// 1. 多关键词 AND + 按大小降序
	res := idx.Search(model.FileSearchRequest{Query: "工具", SortBy: "size", SortOrder: "desc"})
	if res.TotalMatched != 2 || len(res.Items) != 2 {
		t.Fatalf("expected 2 matches for 工具, got %+v", res)
	}
	if res.Items[0].Name != "k8s管理工具.mp4" {
		t.Fatalf("expected largest match first, got %s", res.Items[0].Name)
	}

	// 2. 排除词测试
	res2 := idx.Search(model.FileSearchRequest{Query: "工具 -zip"})
	if res2.TotalMatched != 1 || res2.Items[0].Name != "k8s管理工具.mp4" {
		t.Fatalf("expected exclude -zip to match 1 item, got %+v", res2)
	}

	// 3. 通配符测试
	res3 := idx.Search(model.FileSearchRequest{Query: "*.zip"})
	if res3.TotalMatched != 1 || res3.Items[0].Name != "网络运维工具箱.zip" {
		t.Fatalf("expected wildcard *.zip to match 1 item, got %+v", res3)
	}

	// 4. 类型筛选测试
	res4 := idx.Search(model.FileSearchRequest{FilterType: "video"})
	if res4.TotalMatched != 1 || res4.Items[0].Name != "k8s管理工具.mp4" {
		t.Fatalf("expected video filter to match 1 item, got %+v", res4)
	}
}
