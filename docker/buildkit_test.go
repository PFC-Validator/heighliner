package docker

import (
	"context"
	"time"

	_ "github.com/moby/buildkit/client/connhelper/dockercontainer"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalMountsPreserveContextAndDockerfileRoots(t *testing.T) {
	contextDir := t.TempDir()
	dockerfileDir := t.TempDir()
	t.Chdir(contextDir)
	for path, content := range map[string]string{
		filepath.Join(contextDir, "payload"):       "build context",
		filepath.Join(dockerfileDir, "Dockerfile"): "FROM scratch\nCOPY payload /payload\n",
	} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	mounts, err := localMounts(dockerfileDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ mount, path, want string }{
		{"context", "payload", "build context"},
		{"dockerfile", "Dockerfile", "FROM scratch\nCOPY payload /payload\n"},
	} {
		file, err := mounts[tc.mount].Open(tc.path)
		if err != nil {
			t.Fatal(err)
		}
		content, readErr := io.ReadAll(file)
		closeErr := file.Close()
		if readErr != nil || closeErr != nil {
			t.Fatalf("read: %v; close: %v", readErr, closeErr)
		}
		if string(content) != tc.want {
			t.Fatalf("%s/%s: got %q, want %q", tc.mount, tc.path, content, tc.want)
		}
	}
}

func TestLocalMountsRejectInvalidDockerfileDirectory(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(dir, "missing"), file} {
		if _, err := localMounts(path); err == nil {
			t.Fatalf("expected invalid Dockerfile directory %q to fail", path)
		}
	}
}

// Set HEIGHLINER_TEST_BUILDKIT_ADDR to run a real build against an existing
// BuildKit daemon. This uses scratch and exports locally without pulling or pushing.
func TestBuildKitSmoke(t *testing.T) {
	address := os.Getenv("HEIGHLINER_TEST_BUILDKIT_ADDR")
	if address == "" {
		t.Skip("HEIGHLINER_TEST_BUILDKIT_ADDR is not set")
	}
	contextDir, dockerfileDir := t.TempDir(), t.TempDir()
	t.Chdir(contextDir)
	if err := os.WriteFile("payload", []byte("dependency smoke test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dockerfileDir, "Dockerfile"), []byte("FROM scratch\nCOPY payload /payload\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "image.tar")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	err := BuildDockerImageWithBuildKit(ctx, dockerfileDir, []string{"heighliner-dependency-smoke:local"}, false, output, nil, BuildKitOptions{
		Address: address, Platform: "linux/amd64", LogBuildProgress: "plain",
	})
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(output)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() == 0 {
		t.Fatal("exported image archive is empty")
	}
}
