package quadlet

import (
	"context"
	"log/slog"
	"maps"
	"net"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/dokod-fr/quadboard/internal/domain"
)

var traefikHostRegex = regexp.MustCompile("Host\\(`([^`]+)`\\)")

/*
 * ==== Utility functions =======
 */

// hasTemplateName tells templates and their instances (postgres@.container,
// redis@nextcloud.container) apart: their file name contains '@'.
func hasTemplateName(filename string) bool {
	return strings.Contains(filename, "@")
}

// hasHideLabel tells whether quadboard.hide leaves this container or pod out.
func hasHideLabel(filename string, labels map[string]string) bool {
	val, found := labels["quadboard.hide"]
	if !found {
		return false
	}
	hide, err := strconv.ParseBool(val)
	if err != nil {
		slog.Warn("Invalid quadboard.hide label, ignored",
			slog.String("name", filename),
			slog.String("value", val),
		)
		return false
	}
	return hide
}

// kindOf classifies a resource once its metadata is known. A oneshot unit runs a
// task and exits: whatever its labels say, it is never an application.
func kindOf(res *domain.Resource, oneshot, enabled bool) domain.Kind {
	switch {
	case oneshot:
		return domain.KindTask
	case res.URL != "":
		return domain.KindApp
	case enabled:
		return domain.KindService
	default:
		return domain.KindTask
	}
}

// endpoint builds the address Traefik itself uses, from the port (and scheme)
// of its labels. It is nil without a port label: the port is then only in the image.
func endpoint(labels map[string]string, host string, networks []string) *domain.Endpoint {
	const prefix, suffix = "traefik.http.services.", ".loadbalancer.server.port"

	for _, key := range slices.Sorted(maps.Keys(labels)) {
		if !strings.HasPrefix(key, prefix) || !strings.HasSuffix(key, suffix) {
			continue
		}
		if _, err := strconv.ParseUint(labels[key], 10, 16); err != nil {
			continue
		}
		scheme := "http"
		if labels[strings.TrimSuffix(key, "port")+"scheme"] == "https" {
			scheme = "https"
		}
		return &domain.Endpoint{
			URL:      scheme + "://" + net.JoinHostPort(host, labels[key]) + "/",
			Networks: networks,
		}
	}
	return nil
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

	pods := make(map[string]Pod)
	// Pods that start by themselves, or that one of their containers starts.
	enabledPods := make(map[string]bool)
	// Pods hidden by quadboard.hide: their containers are hidden with them.
	hiddenPods := make(map[string]bool)

	// Every Pod becomes a Resource.
	for _, pod := range model.Pods {
		if hasTemplateName(pod.Filename) {
			continue
		}
		if hasHideLabel(pod.Filename, pod.Labels) {
			hiddenPods[pod.Filename] = true
			continue
		}

		res := &domain.Resource{
			ID:     pod.Filename,
			Name:   pod.Name,
			Source: pod.Filename + ".pod",
			Health: domain.HealthUnknown,
		}
		// Description comes from pod first
		res.Description = pod.Description

		enrichResource(res, pod.Labels)

		add(pod.Filename, pod.Path, res)
		enabledPods[pod.Filename] = enabledPods[pod.Filename] || pod.Enabled
		if _, exists := pods[pod.Filename]; !exists {
			pods[pod.Filename] = pod
		}
	}

	// Standalone containers become Resources.
	// Containers belonging to a Pod enrich the Pod Resource.
	for _, container := range model.Containers {
		if hasTemplateName(container.Filename) || hiddenPods[container.Pod] || hasHideLabel(container.Filename, container.Labels) {
			continue
		}

		// Case: container standalone
		if container.Pod == "" {
			res := &domain.Resource{
				ID:     container.Filename,
				Name:   container.Name,
				Source: container.Filename + ".container",
				Health: domain.HealthUnknown,
			}
			res.Description = container.Description
			enrichResource(res, container.Labels)
			res.Containers = []domain.Container{{Name: container.RuntimeName, Image: container.Image}}
			res.Kind = kindOf(res, container.Oneshot, container.Enabled)
			res.Endpoint = endpoint(container.Labels, container.RuntimeName, container.Networks)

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

		podRes.Containers = append(podRes.Containers, domain.Container{Name: container.RuntimeName, Image: container.Image})

		// An init container of the pod says nothing about the application itself.
		if container.Oneshot {
			continue
		}
		enabledPods[container.Pod] = enabledPods[container.Pod] || container.Enabled

		// On the network, the containers of a pod answer to the name of the pod.
		if podRes.Endpoint == nil {
			pod := pods[container.Pod]
			podRes.Endpoint = endpoint(container.Labels, pod.RuntimeName, pod.Networks)
		}

		// If not found in Pod, it would be in container
		if podRes.Description == "" && container.Description != "" {
			podRes.Description = container.Description
		}

		enrichResource(podRes, container.Labels)
		images[container.Pod] = append(images[container.Pod], container.Image)
	}

	// The URL of a pod may come from its containers: classify it last.
	for _, pod := range model.Pods {
		if res, ok := resources[pod.Filename]; ok && res.Kind == "" {
			res.Kind = kindOf(res, false, enabledPods[pod.Filename])
		}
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
	// 0. Name (ContainerName= / PodName= otherwise)
	if val, ok := labels["quadboard.name"]; ok && val != "" {
		res.Name = val
	}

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
