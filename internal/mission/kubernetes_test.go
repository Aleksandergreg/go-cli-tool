package mission

import "testing"

func TestKubernetesWorldAndSchema(t *testing.T) {
	catalog, err := LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	worlds := catalog.Worlds(TrackKubernetes)
	if len(worlds) != 2 || worlds[0].Name != "Checkout on Call" || len(worlds[0].Missions) != 3 {
		t.Fatal("missing Kubernetes world")
	}
	if worlds[1].Name != "Checkout Routing" || len(worlds[1].Missions) != 2 || worlds[1].Missions[0].Number != 46 || worlds[1].Missions[1].Number != 47 {
		t.Fatalf("unexpected Kubernetes routing world: %#v", worlds[1])
	}
	item := worlds[0].Missions[2]
	for _, change := range []func(*Mission){
		func(m *Mission) { m.Track = TrackLinux },
		func(m *Mission) { m.StartDir = "/" },
		func(m *Mission) { m.Kubernetes[0].Name = m.Kubernetes[1].Name },
		func(m *Mission) { m.Kubernetes[0].Kind = "Secret" },
		func(m *Mission) { m.Validation.All[0].Value = "foreign" },
		func(m *Mission) { *m.Validation.All[0].Count = 4 },
	} {
		bad := cloneMission(item)
		change(&bad)
		if validateMission(bad) == nil {
			t.Fatal("invalid Kubernetes mission accepted")
		}
	}
	if err := validateMission(item); err != nil {
		t.Fatal(err)
	}
}

func TestServiceFixtureAndBackendReferences(t *testing.T) {
	catalog, err := LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	item, _ := catalog.Find("47")
	for name, change := range map[string]func(*Mission){
		"invalid service name":  func(m *Mission) { m.Service.Name = "other/name" },
		"invalid selector":      func(m *Mission) { m.Service.App = "a,b" },
		"missing service":       func(m *Mission) { m.Service = nil },
		"unknown target":        func(m *Mission) { m.Validation.All[0].Value = "missing" },
		"unstable backend name": func(m *Mission) { m.Kubernetes[0].Kind = "Deployment" },
		"irrelevant count":      func(m *Mission) { n := 2; m.Validation.All[0].Count = &n },
	} {
		t.Run(name, func(t *testing.T) {
			bad := cloneMission(item)
			change(&bad)
			if validateMission(bad) == nil {
				t.Fatal("invalid Service mission accepted")
			}
		})
	}
	linux, _ := catalog.Find("1")
	linux.Service = item.Service
	if validateMission(linux) == nil {
		t.Fatal("Service outside kind accepted")
	}
	item.Service.Name = "modified"
	again, _ := catalog.Find("47")
	if again.Service.Name != "checkout" {
		t.Fatal("catalog Service mutated through copy")
	}
}
