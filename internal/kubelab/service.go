package kubelab

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
)

// Read the selector and the controller's published endpoints separately. Either
// can still reflect the previous release immediately after a selector change.
func (e *environment) serviceBackendsReady(ctx context.Context, app string) (bool, error) {
	pods, err := e.item.ServiceBackendPods(app)
	if err != nil {
		return false, err
	}
	name := e.item.Service.Name
	out, err := e.kube(ctx, "", true, "get", "service/"+name, "-o", "json")
	if err != nil {
		return false, err
	}
	var svc struct {
		Spec struct{ Selector map[string]string }
	}
	if err := json.Unmarshal([]byte(out), &svc); err != nil {
		return false, err
	}
	if !maps.Equal(svc.Spec.Selector, map[string]string{"app": app}) {
		return false, nil
	}

	out, err = e.kube(ctx, "", true, "get", "endpointslices.discovery.k8s.io", "-l", "kubernetes.io/service-name="+name, "-o", "json")
	if err != nil {
		return false, err
	}
	return readyServiceEndpoints(out, pods)
}

func readyServiceEndpoints(output string, pods []string) (bool, error) {
	var list struct {
		Items []struct {
			Endpoints []struct {
				Conditions struct{ Ready, Terminating bool }
				TargetRef  struct{ Kind, Namespace, Name string }
			}
		}
	}
	if err := json.Unmarshal([]byte(output), &list); err != nil {
		return false, err
	}
	found := make(map[string]bool, len(pods))
	for _, slice := range list.Items {
		for _, endpoint := range slice.Endpoints {
			target := endpoint.TargetRef
			if !endpoint.Conditions.Ready || endpoint.Conditions.Terminating || target.Kind != "Pod" || target.Namespace != namespace || !slices.Contains(pods, target.Name) {
				return false, nil
			}
			found[target.Name] = true
		}
	}
	return len(found) == len(pods), nil
}
