package navigation

import "testing"

func TestFormPath(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want string
	}{
		{name: "form", id: "da-form-4856", want: "/forms/da-form-4856"},
		{name: "slash is escaped", id: "form/one", want: "/forms/form%2Fone"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := FormPath(test.id); got != test.want {
				t.Errorf("FormPath(%q) = %q, want %q", test.id, got, test.want)
			}
		})
	}
}
