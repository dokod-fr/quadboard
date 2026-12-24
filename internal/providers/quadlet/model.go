package quadlet

type Model struct {
	Pods       []Pod
	Containers []Container
	Volumes    []Volume
}

// Pod and Container are identified by Filename (without extension), as systemd
// and Quadlet do: it is what Pod= refers to. Name is only for display.
type Pod struct {
	Name        string // PodName=, or Filename when not set
	Filename    string // nextcloud
	Path        string
	Description string
	Labels      map[string]string
}

type Container struct {
	Name        string // ContainerName=, or Filename when not set
	Filename    string // nextcloud-app
	Path        string
	Description string
	Pod         string
	Image       string
	Oneshot     bool // Type=oneshot in [Service]: runs a task and exits
	Labels      map[string]string
}

type Volume struct {
	Name string
	Path string
}
