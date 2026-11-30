package mission

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

const MaxReplicas = 3

var workloadName = regexp.MustCompile("^[a-z][a-z0-9]*(-[a-z0-9]+)*$")

func (m Mission) ValidateKubernetesFixtures() error {
	if s := m.Service; s != nil {
		if !validKubeName(s.Name) || !validKubeName(s.App) {
			return fmt.Errorf("invalid Service name or app selector")
		}
	}
	items := m.Kubernetes
	if len(items) < 1 || len(items) > 4 {
		return fmt.Errorf("declare between one and four Kubernetes workloads")
	}
	names := map[string]bool{}
	for _, w := range items {
		if !validKubeName(w.Name) || names[w.Name] {
			return fmt.Errorf("invalid or duplicate workload name %q", w.Name)
		}
		names[w.Name] = true
		if w.Kind != "Pod" && w.Kind != "Deployment" {
			return fmt.Errorf("unsupported workload kind %q", w.Kind)
		}
		if !validKubeName(w.App) {
			return fmt.Errorf("invalid app label %q", w.App)
		}
		if strings.TrimSpace(w.Log) == "" || len(w.Log) > 256 || strings.IndexFunc(w.Log, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
			return fmt.Errorf("expected one printable fixture log line")
		}
	}
	return nil
}

func validKubeName(name string) bool {
	return len(name) <= 40 && workloadName.MatchString(name)
}

// ServiceBackendPods resolves the exact, stable Pod identities expected for an app.
func (m Mission) ServiceBackendPods(app string) ([]string, error) {
	if m.Service == nil {
		return nil, fmt.Errorf("service_backends_ready requires a declared Service")
	}
	var pods []string
	for _, w := range m.Kubernetes {
		if w.App == app {
			if w.Kind != "Pod" {
				return nil, fmt.Errorf("Service backend %q must be a named Pod", w.Name)
			}
			pods = append(pods, w.Name)
		}
	}
	if len(pods) == 0 {
		return nil, fmt.Errorf("no fixture Pods for Service selector app=%s", app)
	}
	return pods, nil
}

func (m Mission) HasWorkload(kind, name string) bool {
	for _, w := range m.Kubernetes {
		if w.Kind == kind && w.Name == name {
			return true
		}
	}
	return false
}
