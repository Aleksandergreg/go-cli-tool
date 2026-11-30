package kubelab

import (
	"testing"

	"github.com/aleksandergregersen/opsquest/internal/mission"
)

func TestTeachingGrammar(t *testing.T) {
	item := mission.Mission{Kubernetes: []mission.Workload{{Kind: "Pod", Name: "worker", App: "checkout"}, {Kind: "Deployment", Name: "api", App: "checkout"}}}
	for _, line := range []string{
		"kubectl get pods",
		"kubectl get po --selector app=checkout",
		"kubectl logs pod/worker",
		"kubectl get deploy",
		"kubectl scale deployment/api --replicas=1",
		"kubectl scale deployment/api --replicas=3",
		"help kubectl",
	} {
		if _, err := parse(line, item); err != nil {
			t.Errorf("%s: %v", line, err)
		}
	}
	for _, line := range []string{
		"kubectl get pods -A",
		"kubectl get pods -n kube-system",
		"kubectl logs worker --follow",
		"kubectl logs api",
		"kubectl logs worker; id",
		"kubectl get secrets",
		"kubectl --context prod get pods",
		"kubectl scale deployment/api --replicas=4",
		"kubectl scale deployment/api --replicas=0",
		"kubectl scale deployment/other --replicas=1",
		"help kubectl get",
	} {
		if _, err := parse(line, item); err == nil {
			t.Errorf("accepted %q", line)
		}
	}
}

func TestDeploymentReadiness(t *testing.T) {
	var d deployment
	d.Metadata.Generation = 2
	d.Status.ObservedGeneration = 1
	d.Spec.Replicas = 3
	d.Status.Replicas = 3
	d.Status.UpdatedReplicas = 3
	d.Status.ReadyReplicas = 3
	if d.ready(3) {
		t.Fatal("stale generation accepted")
	}
	d.Status.ObservedGeneration = 2
	d.Status.ReadyReplicas = 2
	if d.ready(3) {
		t.Fatal("pending Pod accepted")
	}
	d.Status.ReadyReplicas = 3
	if !d.ready(3) || d.ready(1) {
		t.Fatal("wrong readiness verdict")
	}
}

func TestServiceGrammar(t *testing.T) {
	svc := &mission.ServiceFixture{Name: "checkout", App: "old"}
	item := mission.Mission{Service: svc, Kubernetes: []mission.Workload{{Kind: "Pod", Name: "api", App: "new"}}}
	set := "kubectl set selector service/checkout app=new"
	if _, err := parse(set, item); err == nil {
		t.Fatal("read-only Service accepted selector change")
	}
	if _, err := parse("kubectl get services", mission.Mission{}); err == nil {
		t.Fatal("accepted undeclared Service")
	}
	svc.Editable = true
	for line, want := range map[string]action{
		"kubectl get svc":             {verb: "services", name: "checkout"},
		"kubectl get pods -l app=old": {verb: "pods", app: "old"},
		set:                           {verb: "selector", name: "checkout", app: "new"},
		"kubectl set selector service/checkout app=old": {verb: "selector", name: "checkout", app: "old"},
	} {
		got, err := parse(line, item)
		if err != nil || got != want {
			t.Errorf("%s: %+v %v", line, got, err)
		}
	}
	for _, line := range []string{"kubectl get services -A", "kubectl set selector service/other app=new", set + " -n kube-system", "kubectl set selector service/checkout app=unknown", "kubectl set selector service/checkout app=new,tier=api", "kubectl set selector service/checkout tier=new", "kubectl patch service/checkout"} {
		if _, err := parse(line, item); err == nil {
			t.Errorf("accepted %q", line)
		}
	}
}
