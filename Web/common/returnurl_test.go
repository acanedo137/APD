package common

import "testing"

func TestBrowseReturnURL(t *testing.T) {
	for _, test := range []struct {
		value string
		want  string
	}{
		{value: "/browse?kind=form&type=da_form", want: "/browse?kind=form&type=da_form"},
		{value: "/browse", want: "/browse"},
		{value: "/forms", want: ""},
		{value: "https://evil.example/browse", want: ""},
		{value: "//evil.example/browse", want: ""},
	} {
		if got := BrowseReturnURL(test.value); got != test.want {
			t.Errorf("BrowseReturnURL(%q) = %q, want %q", test.value, got, test.want)
		}
	}
}
