package common

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestPaginationUsesThemeAwareContrast(t *testing.T) {
	var output bytes.Buffer
	if err := Pagination("Results", 2, 3, "/browse?page=1", "/browse?page=3").Render(context.Background(), &output); err != nil {
		t.Fatalf("Pagination().Render() error = %v", err)
	}
	body := output.String()
	for _, want := range []string{"bg-theme-surface-raised", "text-theme-text", "text-theme-link", "Page 2 of 3", "Previous", "Next"} {
		if !strings.Contains(body, want) {
			t.Errorf("pagination does not contain %q", want)
		}
	}
	if strings.Contains(body, "text-white") {
		t.Error("pagination contains hard-coded white text")
	}
}
