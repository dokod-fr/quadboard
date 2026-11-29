package quadlet

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/dokod-fr/quadboard/internal/config"
	"github.com/dokod-fr/quadboard/internal/domain"
)

func TestBuild(t *testing.T) {
	model, err := Load(filepath.Join("testdata", "registry"))
	if err != nil {
		t.Fatal(err)
	}

	if err := Parse(model); err != nil {
		t.Fatal(err)
	}

	resources, err := Build(model, &config.QuadletConfig{})
	if err != nil {
		t.Fatal(err)
	}

	if len(resources) != 4 {
		t.Fatalf("expected 4 resources, got %d", len(resources))
	}

	fmt.Println("Resources built:")
	for _, resource := range resources {
		fmt.Printf("- %s\n", resource.Name)
	}
	assertContainsResource(t, resources, "dozzle")
	assertContainsResource(t, resources, "nextcloud")
	assertContainsResource(t, resources, "lldap")
	assertContainsResource(t, resources, "traefik")

	assertNotContainsResource(t, resources, "proxy")
	assertNotContainsResource(t, resources, "nextcloud-app")
	assertNotContainsResource(t, resources, "nextcloud-nginx")
}

func assertContainsResource(t *testing.T, resources []domain.Resource, name string) {
	t.Helper()

	for _, resource := range resources {
		if resource.Name == name {
			return
		}
	}

	t.Fatalf("resource %q not found", name)
}

func assertNotContainsResource(t *testing.T, resources []domain.Resource, name string) {
	t.Helper()

	for _, resource := range resources {
		if resource.Name == name {
			t.Fatalf("unexpected resource %q", name)
		}
	}
}

func TestBuildIdentifiesByFilename(t *testing.T) {
	model, err := Load(filepath.Join("testdata", "naming"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Parse(model); err != nil {
		t.Fatal(err)
	}

	resources, err := Build(model, &config.QuadletConfig{})
	if err != nil {
		t.Fatal(err)
	}

	byID := make(map[string]domain.Resource, len(resources))
	for _, r := range resources {
		byID[r.ID] = r
	}
	if len(byID) != 3 {
		t.Fatalf("expected 3 resources (whoami, it-tools, media), got %+v", resources)
	}

	// Without ContainerName=, the file name is used: no empty name, no overwrite.
	for _, id := range []string{"whoami", "it-tools"} {
		if r, ok := byID[id]; !ok || r.Name != id {
			t.Errorf("expected resource %q named after its file, got %+v", id, r)
		}
	}

	// PodName= is displayed, but Pod=media.pod resolves through the file name.
	media, ok := byID["media"]
	if !ok {
		t.Fatalf("pod resource %q not found", "media")
	}
	if media.Name != "jellyfin-pod" {
		t.Errorf("expected display name %q, got %q", "jellyfin-pod", media.Name)
	}
	if media.URL != "https://media.example.com" || media.Group != "media" {
		t.Errorf("container metadata not merged into pod resource: %+v", media)
	}
}
