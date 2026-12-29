package ytdlp

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStreamFormatUsesIsolatedTempDir(t *testing.T) {
	scriptDir := t.TempDir()
	fakeYtdlp := filepath.Join(scriptDir, "yt-dlp")
	// Simulate hlsnative writing --Frag1 to its current working directory,
	// then print the working directory path to stdout so the test can verify
	// isolation and cleanup.
	script := "#!/bin/sh\nset -e\necho frag > ./--Frag1\npwd\n"
	if err := os.WriteFile(fakeYtdlp, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake yt-dlp: %v", err)
	}

	runner := &Runner{YtdlpBin: fakeYtdlp}
	var out bytes.Buffer
	if err := runner.StreamFormat(context.Background(), "https://example.com/watch?v=1", "230", &out); err != nil {
		t.Fatalf("StreamFormat failed: %v", err)
	}

	workDir := strings.TrimSpace(out.String())
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if workDir == "" || workDir == cwd {
		t.Fatalf("expected isolated temp working directory, got %q (cwd=%q)", workDir, cwd)
	}
	if _, err := os.Stat(workDir); !os.IsNotExist(err) {
		t.Fatalf("expected temp dir %q to be cleaned up after stream, stat err=%v", workDir, err)
	}
}
