package scaffold

import "testing"

func TestNormalizeFramework(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "empty defaults", input: "", want: FrameworkStdlib},
		{name: "stdlib alias", input: "net/http", want: FrameworkStdlib},
		{name: "gin", input: "gin", want: FrameworkGin},
		{name: "echo", input: "echo", want: FrameworkEcho},
		{name: "fiber", input: "fiber", want: FrameworkFiber},
		{name: "invalid", input: "beego", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NormalizeFramework(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("NormalizeFramework(%q) expected error", tc.input)
				}
				return
			}

			if err != nil {
				t.Fatalf("NormalizeFramework(%q) error = %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("NormalizeFramework(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}
