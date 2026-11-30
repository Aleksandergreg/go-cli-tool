package kubelab

import (
	"strings"
	"testing"
)

func TestReadyServiceEndpoints(t *testing.T) {
	const blue = `{"conditions":{"ready":true},"targetRef":{"kind":"Pod","namespace":"checkout","name":"api-blue"}}`
	green := strings.ReplaceAll(blue, "api-blue", "api-green")
	list := func(endpoints ...string) string {
		return `{"items":[{"endpoints":[` + strings.Join(endpoints, ",") + `]}]}`
	}
	for _, tc := range []struct {
		name, output string
		want         bool
	}{
		{"converged", list(green, blue), true},
		{"separate slices", `{"items":[{"endpoints":[` + blue + `]},{"endpoints":[` + green + `]}]}`, true},
		{"no slices", `{"items":[]}`, false},
		{"missing Pod", list(blue, blue), false},
		{"worker still present", list(green, blue, strings.ReplaceAll(blue, "api-blue", "worker")), false},
		{"unready", list(blue, strings.ReplaceAll(green, "true", "false")), false},
		{"unknown readiness", list(blue, strings.ReplaceAll(green, `"ready":true`, `"ready":null`)), false},
		{"terminating", list(blue, strings.ReplaceAll(green, `"ready":true`, `"ready":true,"terminating":true`)), false},
		{"foreign namespace", list(blue, strings.ReplaceAll(green, "checkout", "other")), false},
		{"wrong kind", list(blue, strings.ReplaceAll(green, "Pod", "Service")), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := readyServiceEndpoints(tc.output, []string{"api-blue", "api-green"})
			if err != nil || got != tc.want {
				t.Fatalf("ready = %v, %v", got, err)
			}
		})
	}
	if _, err := readyServiceEndpoints("invalid JSON", []string{"api-blue"}); err == nil {
		t.Fatal("malformed observation accepted")
	}
}
