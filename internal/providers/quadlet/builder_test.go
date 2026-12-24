package quadlet

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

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

	resources, err := Build(model, nil)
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

	resources, err := Build(model, nil)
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

func buildFiles(t *testing.T, files map[string]string) map[string]domain.Resource {
	t.Helper()

	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	model, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := Parse(model); err != nil {
		t.Fatal(err)
	}
	resources, err := Build(model, nil)
	if err != nil {
		t.Fatal(err)
	}

	byID := make(map[string]domain.Resource, len(resources))
	for _, r := range resources {
		byID[r.ID] = r
	}
	return byID
}

func TestBuildHideLabel(t *testing.T) {
	resources := buildFiles(t, map[string]string{
		"hidden.container":  "[Container]\nLabel=\"quadboard.hide=true\"\n",
		"shown.container":   "[Container]\nLabel=quadboard.hide=false\n",
		"invalid.container": "[Container]\nLabel=quadboard.hide=maybe\n",

		// A hidden container does not enrich its pod.
		"media.pod":              "[Pod]\n",
		"media-app.container":    "[Container]\nPod=media.pod\n",
		"media-hidden.container": "[Container]\nPod=media.pod\nLabel=quadboard.hide=true\nLabel=quadboard.group=hidden\n",

		// A hidden pod hides its containers.
		"secret.pod":           "[Pod]\nLabel=quadboard.hide=true\n",
		"secret-app.container": "[Container]\nPod=secret.pod\n",
	})

	ids := slices.Sorted(maps.Keys(resources))
	if want := []string{"invalid", "media", "shown"}; !slices.Equal(ids, want) {
		t.Errorf("resources = %v, want %v", ids, want)
	}
	if media := resources["media"]; media.Group != "" || len(media.Containers) != 1 {
		t.Errorf("hidden container must not enrich its pod, got %+v", media)
	}
}

func TestBuildKind(t *testing.T) {
	const (
		install = "[Install]\nWantedBy=default.target\n"
		oneshot = "[Service]\nType=oneshot\n"
		url     = "Label=quadboard.url=https://app.example.com\n"
	)
	resources := buildFiles(t, map[string]string{
		"app.container":          "[Container]\n" + url,
		"vpn.container":          "[Container]\n" + install,
		"timer-job.container":    "[Container]\n",
		"init.container":         "[Container]\n" + oneshot,
		"oneshot-url.container":  "[Container]\n" + url + oneshot + install,
		"web.pod":                "[Pod]\n",
		"web-app.container":      "[Container]\nPod=web.pod\n" + url,
		"web-init.container":     "[Container]\nPod=web.pod\nLabel=quadboard.group=init\n" + oneshot,
		"relay.pod":              "[Pod]\n",
		"relay-server.container": "[Container]\nPod=relay.pod\n" + install,
		"batch.pod":              "[Pod]\n",
		"batch-job.container":    "[Container]\nPod=batch.pod\n" + oneshot + install,
	})

	want := map[string]domain.Kind{
		"app":         domain.KindApp,
		"vpn":         domain.KindService,
		"timer-job":   domain.KindTask,
		"init":        domain.KindTask,
		"oneshot-url": domain.KindTask,
		"web":         domain.KindApp,
		"relay":       domain.KindService,
		"batch":       domain.KindTask,
	}
	if len(resources) != len(want) {
		t.Errorf("expected %d resources, got %v", len(want), slices.Sorted(maps.Keys(resources)))
	}
	for id, kind := range want {
		if got := resources[id].Kind; got != kind {
			t.Errorf("%s: kind = %q, want %q", id, got, kind)
		}
	}
	if web := resources["web"]; web.Group != "" || len(web.Containers) != 2 {
		t.Errorf("init container must be listed without enriching its pod, got %+v", web)
	}
}

func TestBuildDetails(t *testing.T) {
	resources := buildFiles(t, map[string]string{
		"rss.pod":           "[Pod]\nPodName=freshrss\n",
		"rss-app.container": "[Container]\nPod=rss.pod\nContainerName=freshrss\nImage=freshrss:1\nLabel=quadboard.name=FreshRSS\n",
		"vpn.container":     "[Container]\nImage=wireguard:1\n",
	})

	rss := resources["rss"]
	if rss.Name != "FreshRSS" || rss.Source != "rss.pod" ||
		!slices.Equal(rss.Containers, []domain.Container{{Name: "freshrss", Image: "freshrss:1"}}) {
		t.Errorf("unexpected details: %+v", rss)
	}
	// Without ContainerName=, Quadlet names the container systemd-<file>.
	vpn := resources["vpn"]
	if vpn.Name != "vpn" || vpn.Source != "vpn.container" ||
		!slices.Equal(vpn.Containers, []domain.Container{{Name: "systemd-vpn", Image: "wireguard:1"}}) {
		t.Errorf("unexpected details: %+v", vpn)
	}
}

func TestBuildEndpoint(t *testing.T) {
	const port = "Label=traefik.http.services.x.loadbalancer.server.port="
	resources := buildFiles(t, map[string]string{
		"solo.container":    "[Container]\nContainerName=my-solo\nNetwork=spider.network:ip=10.0.0.2\nNetwork=other.network\n" + port + "8080\n",
		"default.container": "[Container]\nLabel=traefik.http.services.x.loadbalancer.server.scheme=https\n" + port + "443\n",
		"noport.container":  "[Container]\n",
		"badport.container": "[Container]\n" + port + "8080/evil\n",
		"cloud.pod":         "[Pod]\nPodName=my-cloud\nNetwork=spider.network\n",
		"cloud-a.container": "[Container]\nPod=cloud.pod\n",
		"cloud-b.container": "[Container]\nPod=cloud.pod\nContainerName=nginx\n" + port + "80\n",
	})

	for id, want := range map[string]*domain.Endpoint{
		"solo":    {URL: "http://my-solo:8080/", Networks: []string{"spider.network", "other.network"}},
		"default": {URL: "https://systemd-default:443/"},
		"noport":  nil,
		"badport": nil,
		"cloud":   {URL: "http://my-cloud:80/", Networks: []string{"spider.network"}},
	} {
		if got := resources[id].Endpoint; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: endpoint = %+v, want %+v", id, got, want)
		}
	}
}
