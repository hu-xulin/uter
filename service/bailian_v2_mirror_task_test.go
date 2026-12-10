package service

import (
	"os"
	"strings"
	"testing"
)

// TestBailianV2MirrorSyncTaskIsRegisteredAtStartup is a static guard: the
// mirror pipeline only runs because main.go starts the resident task. When
// that line was missing, nothing ever collected or published a snapshot, so
// the mirror page reported "no published mirror snapshot" forever even though
// every component worked in isolation. Removing the registration must fail
// here rather than silently degrading the feature again.
func TestBailianV2MirrorSyncTaskIsRegisteredAtStartup(t *testing.T) {
	src, err := os.ReadFile("../main.go")
	if err != nil {
		t.Fatalf("read main.go: %v", err)
	}
	if !strings.Contains(string(src), "go service.BailianV2MirrorSyncTask()") {
		t.Fatal("main.go must start the resident Bailian V2 mirror sync task; without it no snapshot is ever published")
	}
}
