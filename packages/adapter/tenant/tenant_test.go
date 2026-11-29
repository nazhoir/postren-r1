package tenant

import "testing"

func TestFromHost(t *testing.T) {
	cases := []struct {
		host string
		want string
		err  bool
	}{
		{"smk-a.postren.example:8090", "smk-a", false},
		{"pilot.localhost:8092", "pilot", false},
		{"smk-a.postren.example.", "smk-a", false},
		{"localhost:8090", "", true},
		{"postren.example", "", true},
		{"www.postren.example", "", true},
		{"api.postren.example", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.host, func(t *testing.T) {
			got, err := FromHost(tc.host)
			if tc.err {
				if err == nil {
					t.Fatalf("FromHost(%q) = %q, want error", tc.host, got)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("FromHost(%q) = %q, %v; want %q", tc.host, got, err, tc.want)
			}
		})
	}
}
