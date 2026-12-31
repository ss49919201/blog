package post

import (
	"regexp"
	"testing"
)

func TestInputNormalize(t *testing.T) {
	got := Input{Title: "  title ", Body: "  a\r\nb\n", PublishedAt: "2027-01-01"}.Normalize()
	want := Input{Title: "title", Body: "  a\nb\n", PublishedAt: "2027-01-01"}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestInputValidate(t *testing.T) {
	tests := map[string]struct {
		in   Input
		want int
	}{
		"valid":            {Input{"t", "b", "2027-01-01"}, 0},
		"all empty":        {Input{}, 3},
		"blank body":       {Input{"t", " \n", "2027-01-01"}, 1},
		"nonexistent date": {Input{"t", "b", "2027-02-30"}, 1},
		"wrong format":     {Input{"t", "b", "2027/01/01"}, 1},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := tt.in.Validate(); len(got) != tt.want {
				t.Errorf("got %q, want %d errors", got, tt.want)
			}
		})
	}
}

func TestNewUUID(t *testing.T) {
	re := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	if id := newUUID(); !re.MatchString(id) {
		t.Errorf("invalid UUID v4: %s", id)
	}
}
