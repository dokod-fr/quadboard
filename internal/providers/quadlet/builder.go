package quadlet

import (
	"context"
	"log/slog"
	"regexp"
	"sort"
	"strings"

	"github.com/dokod-fr/quadboard/internal/domain"
)

var traefikHostRegex = regexp.MustCompile("Host\\(`([^`]+)`\\)")

/*
 * ==== Utility functions =======
 */

// shouldIgnore determine if container or pod should be ignored
func shouldIgnore(name string, labels map[string]string) bool {
	// Ignore Quadlet templates  mean container which name least with '@'
	if strings.Contains(name, "@") {
		return true
	}

	return false
}

/* ======= End utility functions ======== */

// Build turns the parsed model into resources. When a resource has neither icon
// nor logo, its logo is guessed from the container images through logos, after
// the scan and in parallel; a nil resolver disables the guess.
func Build(model *Model, logos LogoResolver) ([]domain.Resource, error) {
	resources := make(map[string]*domain.Resource)
	// Images to guess a logo from, per resource ID, in file order.
	images := make(map[string][]string)

	// Resources are keyed by file name: Pod= refers to the .pod file, not to PodName=,
	// and ContainerName= is optional.
	add := func(id, path string, res *domain.Resource) {
		if _, exists := resources[id]; exists {
			slog.Warn("Quadlet with the same file name already loaded, ignored",
				slog.String("name", id),
				slog.String("path", path),
			)
			return
		}
		resources[id] = res
	}

	// Every Pod becomes a Resource.
	for _, pod := range model.Pods {
		if shouldIgnore(pod.Filename, pod.Labels) {
			continue
		}

		res := &domain.Resource{
			ID:     pod.Filename,
			Name:   pod.Name,
			Health: domain.HealthUnknown,
		}
		// Description comes from pod first
		res.Description = pod.Description

		enrichResource(res, pod.Labels)

		add(pod.Filename, pod.Path, res)
	}

	// Standalone containers become Resources.
	// Containers belonging to a Pod enrich the Pod Resource.
	for _, container := range model.Containers {
		if shouldIgnore(container.Filename, container.Labels) {
			continue
		}

		// Case: container standalone
		if container.Pod == "" {
			res := &domain.Resource{
				ID:     container.Filename,
				Name:   container.Name,
				Health: domain.HealthUnknown,
			}
			res.Description = container.Description
			enrichResource(res, container.Labels)

			add(container.Filename, container.Path, res)
			images[container.Filename] = append(images[container.Filename], container.Image)
			continue
		}

		podRes, ok := resources[container.Pod]
		if !ok {
			slog.Warn("Pod referenced by container not found, container ignored",
				slog.String("container", container.Filename),
				slog.String("pod", container.Pod+".pod"),
			)
			continue
		}

		// If not found in Pod, it would be in container
		if podRes.Description == "" && container.Description != "" {
			podRes.Description = container.Description
		}

		enrichResource(podRes, container.Labels)
		images[container.Pod] = append(images[container.Pod], container.Image)
	}

	guessLogos(resources, images, logos)

	list := make([]domain.Resource, 0, len(resources))
	for _, resource := range resources {
		list = append(list, *resource)
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].Name < list[j].Name
	})

	return list, nil
}

// guessLogos gives a logo to resources without icon nor logo: the first image
// of the resource for which the resolver knows a logo wins.
func guessLogos(resources map[string]*domain.Resource, images map[string][]string, logos LogoResolver) {
	if logos == nil {
		return
	}

	var names []string
	seen := make(map[string]bool)
	for id, res := range resources {
		if res.Icon != "" || res.Logo != "" {
			continue
		}
		for _, image := range images[id] {
			if name := logoName(image); name != "" && !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		}
	}

	found := resolveLogos(context.Background(), logos, names)

	for id, res := range resources {
		if res.Icon != "" || res.Logo != "" {
			continue
		}
		for _, image := range images[id] {
			if url, ok := found[logoName(image)]; ok {
				res.Logo = url
				break
			}
		}
	}
}

// Use Quadboard labels (first class citizen)
func enrichResource(res *domain.Resource, labels map[string]string) {
	// 1. Group
	if val, ok := labels["quadboard.group"]; ok {
		res.Group = val
	}

	// 2. Icon
	if val, ok := labels["quadboard.icon"]; ok {
		res.Icon = val
	}

	// 3. Logo (Quadboard label; otherwise guessed from the image in guessLogos)
	if val, ok := labels["quadboard.logo"]; ok {
		res.Logo = val
	}

	// 4. Description
	if val, ok := labels["quadboard.description"]; ok {
		res.Description = val
	} else if res.Description == "" {
		if val, ok := labels["io.containers.description"]; ok {
			res.Description = val
		} else if val, ok := labels["org.opencontainers.image.description"]; ok {
			res.Description = val
		}
	}

	// 5. URL
	if val, ok := labels["quadboard.url"]; ok {
		res.URL = val
	} else if res.URL == "" {
		for key, value := range labels {
			if strings.HasPrefix(key, "traefik.http.routers.") && strings.HasSuffix(key, ".rule") {
				matches := traefikHostRegex.FindStringSubmatch(value)
				if len(matches) > 1 {
					res.URL = "https://" + matches[1]
					break
				}
			}
		}
	}
}
