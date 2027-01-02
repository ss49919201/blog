package post

import (
	"errors"
	"slices"
	"testing"
)

func TestParse(t *testing.T) {
	c, err := Parse(Input{Title: "  title ", Body: "  a\r\n**b**\n", PublishedAt: "2027-01-01"})
	if err != nil {
		t.Fatal(err)
	}
	want := Content{
		title:       Title{"title"},
		body:        Body{markdown: "  a\n**b**\n", html: "<p>a<br>\n<strong>b</strong></p>\n"},
		publishedAt: Date{"2027-01-01"},
	}
	if c != want {
		t.Errorf("got %+v, want %+v", c, want)
	}
}

func TestParseInvalid(t *testing.T) {
	tests := map[string]struct {
		in   Input
		want []Violation
	}{
		"all empty":        {Input{}, []Violation{TitleBlank, BodyBlank, DateInvalid}},
		"blank title":      {Input{" 　", "b", "2027-01-01"}, []Violation{TitleBlank}},
		"blank body":       {Input{"t", " \r\n", "2027-01-01"}, []Violation{BodyBlank}},
		"nonexistent date": {Input{"t", "b", "2027-02-30"}, []Violation{DateInvalid}},
		"wrong format":     {Input{"t", "b", "2027/01/01"}, []Violation{DateInvalid}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Parse(tt.in)
			invalid, ok := errors.AsType[*InvalidError](err)
			if !ok {
				t.Fatalf("err = %v, want *InvalidError", err)
			}
			if !slices.Equal(invalid.Violations, tt.want) {
				t.Errorf("got %v, want %v", invalid.Violations, tt.want)
			}
		})
	}
}
