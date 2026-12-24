package quadlet

import (
	"log/slog"
	"strings"

	"github.com/dokod-fr/quadboard/internal/providers/quadlet/unitfile"
)

// Parse reads every loaded file. A file that cannot be read is logged and
// removed from the model, so that it does not prevent the others from showing.
func Parse(model *Model) error {
	pods := model.Pods[:0]
	for _, pod := range model.Pods {
		if err := parsePod(&pod); err != nil {
			logParseError(pod.Path, err)
			continue
		}
		pods = append(pods, pod)
	}
	model.Pods = pods

	containers := model.Containers[:0]
	for _, container := range model.Containers {
		if err := parseContainer(&container); err != nil {
			logParseError(container.Path, err)
			continue
		}
		containers = append(containers, container)
	}
	model.Containers = containers

	return nil
}

func logParseError(path string, err error) {
	slog.Warn("Quadlet file could not be parsed, ignored",
		slog.String("path", path),
		slog.Any("error", err),
	)
}

func parsePod(p *Pod) error {
	file, err := unitfile.ParseFile(p.Path)
	if err != nil {
		return err
	}

	p.Name = displayName(file.Section("Pod").First("PodName"), p.Filename)
	p.Description = file.Section("Unit").First("Description")

	p.RuntimeName = displayName(file.Section("Pod").First("PodName"), "systemd-"+p.Filename)
	p.Networks = networks(file.Section("Pod")["Network"])
	p.Enabled = isEnabled(file)

	p.Labels = parseLabels(file.Section("Pod")["Label"])

	return nil
}

func parseContainer(c *Container) error {
	file, err := unitfile.ParseFile(c.Path)
	if err != nil {
		return err
	}

	c.Name = displayName(file.Section("Container").First("ContainerName"), c.Filename)
	c.Description = file.Section("Unit").First("Description")
	c.Image = file.Section("Container").First("Image")
	c.RuntimeName = displayName(file.Section("Container").First("ContainerName"), "systemd-"+c.Filename)
	c.Networks = networks(file.Section("Container")["Network"])
	c.Enabled = isEnabled(file)
	c.Oneshot = strings.EqualFold(file.Section("Service").First("Type"), "oneshot")

	if pod := file.Section("Container").First("Pod"); pod != "" {
		c.Pod = strings.TrimSuffix(pod, ".pod")
	}

	c.Labels = parseLabels(file.Section("Container")["Label"])

	return nil
}

// isEnabled tells whether systemd starts the unit by itself, at boot or with another unit.
func isEnabled(file unitfile.UnitFile) bool {
	install := file.Section("Install")
	return install.First("WantedBy") != "" || install.First("RequiredBy") != ""
}

// networks returns the network names, without their options ("spider.network:ip=10.0.0.2").
func networks(values []string) []string {
	var names []string
	for _, value := range values {
		if name, _, _ := strings.Cut(value, ":"); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// displayName falls back to the file name when PodName= / ContainerName= is not set.
func displayName(directive, filename string) string {
	if directive != "" {
		return directive
	}
	return filename
}

// Transform array in dic key/value
func parseLabels(rawLabels []string) map[string]string {
	labels := make(map[string]string)
	for _, l := range rawLabels {
		// Got away quote (ex: Label="key=val")
		l = strings.Trim(l, `"`)

		parts := strings.SplitN(l, "=", 2)
		if len(parts) == 2 {
			labels[parts[0]] = parts[1]
		}
	}
	return labels
}
