package domain

// Kind tells how a resource is meant to be used.
type Kind string

const (
	// KindApp has a web interface to open. It is also what an empty Kind means.
	KindApp Kind = "app"
	// KindService runs in the background, without a web interface.
	KindService Kind = "service"
	// KindTask has no web interface either and does not start by itself:
	// something else runs it (a timer, another service).
	KindTask Kind = "task"
)

type Resource struct {
	ID          string
	Name        string
	Description string
	URL         string
	Icon        string
	Logo        string
	Group       string
	Kind        Kind
	Tags        []string
	Health      HealthStatus
	Actions     []Action

	// Technical details, only sent to administrators.
	Source     string // where the resource was declared, e.g. nextcloud.pod
	Containers []Container
}

// Container is one of the containers a resource is made of.
type Container struct {
	Name  string // name at runtime, as in podman ps
	Image string
}
