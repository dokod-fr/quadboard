package quadlet

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	model, err := Load(filepath.Join("testdata", "registry"))
	if err != nil {
		t.Fatal(err)
	}

	if err := Parse(model); err != nil {
		t.Fatal(err)
	}

	assertContainsPod(t, model, "nextcloud")
	assertContainsContainer(t, model, "nextcloud")
	assertContainsContainer(t, model, "dozzle")

	// Vérifications des métadonnées...
	container := findContainer(t, model, "nextcloud")

	if container.Pod != "nextcloud" {
		t.Fatalf("pod = %q, want %q", container.Pod, "nextcloud")
	}

	container = findContainer(t, model, "dozzle")

	if container.Pod != "" {
		t.Fatalf("expected no pod")
	}
}

func findContainer(t *testing.T, model *Model, name string) *Container {
	t.Helper()

	for i := range model.Containers {
		if model.Containers[i].Name == name {
			return &model.Containers[i]
		}
	}

	t.Fatalf("container %q not found", name)
	return nil
}

func TestParseSkipsUnreadableFiles(t *testing.T) {
	dir := t.TempDir()

	good := "[Container]\nContainerName=good\nImage=docker.io/library/nginx:1\n"
	if err := os.WriteFile(filepath.Join(dir, "good.container"), []byte(good), 0o644); err != nil {
		t.Fatal(err)
	}
	// A line longer than bufio.Scanner's 64 KiB limit makes the parser fail,
	// whatever the permissions of the user running the tests.
	bad := "[Container]\nLabel=x=" + strings.Repeat("a", 70*1024) + "\n"
	if err := os.WriteFile(filepath.Join(dir, "bad.container"), []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bad.pod"), []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}

	model, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := Parse(model); err != nil {
		t.Fatalf("Parse() must not fail because of one file, got %v", err)
	}

	if len(model.Pods) != 0 {
		t.Errorf("Expected the unreadable pod to be dropped, got %+v", model.Pods)
	}
	if len(model.Containers) != 1 || model.Containers[0].Name != "good" {
		t.Errorf("Expected only the readable container, got %+v", model.Containers)
	}
}
