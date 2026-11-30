package game

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/aleksandergregersen/opsquest/internal/mission"
)

// Catalog tests exercise authored objectives without provisioning a cluster.
// The adapter's integration suite runs the same incidents on kind.
type missionKubernetesEnvironment struct {
	item       mission.Mission
	replicas   map[string]int
	serviceApp string
}

func newMissionKubernetesEnvironment(item mission.Mission) *missionKubernetesEnvironment {
	e := &missionKubernetesEnvironment{item: item, replicas: map[string]int{}}
	if item.Service != nil {
		e.serviceApp = item.Service.App
	}
	for _, w := range item.Kubernetes {
		if w.Kind == "Deployment" {
			e.replicas[w.Name] = 1
		}
	}
	return e
}

func (e *missionKubernetesEnvironment) PromptLabel() string                { return "checkout" }
func (e *missionKubernetesEnvironment) Close() error                       { return nil }
func (e *missionKubernetesEnvironment) CompletionSource() CompletionSource { return nil }
func (e *missionKubernetesEnvironment) Observe(_ context.Context, c mission.Condition) (bool, error) {
	if c.Type == mission.ConditionServiceBackendsReady {
		return e.serviceApp == c.Value, nil
	}
	return c.Type == mission.ConditionDeploymentReady && c.Count != nil && e.replicas[c.Value] == *c.Count, nil
}

func (e *missionKubernetesEnvironment) Execute(_ context.Context, line string) (Execution, error) {
	words := strings.Fields(line)
	if svc := e.item.Service; svc != nil {
		if line == "kubectl get services" {
			return Execution{Output: svc.Name + " " + e.serviceApp}, nil
		}
		if svc.Editable && len(words) == 5 && words[1] == "set" && words[2] == "selector" && words[3] == "service/"+svc.Name {
			for _, w := range e.item.Kubernetes {
				if words[4] == "app="+w.App {
					e.serviceApp = w.App
					return Execution{}, nil
				}
			}
		}
	}
	var rows []string
	for _, w := range e.item.Kubernetes {
		switch {
		case line == "kubectl get pods", len(words) == 5 && words[1] == "get" && words[4] == "app="+w.App:
			rows = append(rows, w.Name+" Running")
		case len(words) == 3 && words[1] == "logs" && words[2] == w.Name:
			return Execution{Output: w.Log}, nil
		case len(words) == 4 && words[1] == "scale" && words[2] == "deployment/"+w.Name:
			n, err := strconv.Atoi(strings.TrimPrefix(words[3], "--replicas="))
			if err != nil {
				return Execution{}, err
			}
			e.replicas[w.Name] = n
			return Execution{}, nil
		}
	}
	if len(rows) > 0 {
		return Execution{Output: strings.Join(rows, "\n")}, nil
	}
	return Execution{}, fmt.Errorf("unsupported test command %q", line)
}

func TestCheckoutRoutingOutcomes(t *testing.T) {
	catalog, err := mission.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		mission, command string
		complete         bool
	}{
		{"46", "kubectl get services", false},
		{"46", "kubectl get pods", false},
		{"46", "kubectl get pods -l app=receipts", false},
		{"46", "kubectl get po --selector app=checkout-api", true},
		{"47", "kubectl get pods -l app=checkout-v2", false},
		{"47", "kubectl set selector service/checkout app=receipts", false},
		{"47", "kubectl set selector service/checkout app=checkout-v2", true},
	} {
		t.Run(tc.mission+"/"+tc.command, func(t *testing.T) {
			item, _ := catalog.Find(tc.mission)
			env := newMissionKubernetesEnvironment(item)
			result, err := env.Execute(t.Context(), tc.command)
			if err != nil {
				t.Fatal(err)
			}
			outcomes, err := evaluateOutcomes(t.Context(), item.Validation, env, result.Output)
			if err != nil || allOutcomesSatisfied(outcomes) != tc.complete {
				t.Fatalf("outcomes %+v, err %v", outcomes, err)
			}
		})
	}
}
