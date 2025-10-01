package gohtml

import (
	"fmt"
	"testing"
)

func TestRender(t *testing.T) {
	tests := []struct {
		name string
		tags []Tag
		want string
	}{
		{
			name: "simple tag",
			tags: []Tag{P("hello")},
			want: "<p>hello</p>",
		},
		{
			name: "tag with attribute",
			tags: []Tag{P("hello", "id", "my-p")},
			want: `<p id="my-p">hello</p>`,
		},
		{
			name: "nested tags",
			tags: []Tag{Div(P("hello"))},
			want: "<div><p>hello</p></div>",
		},
		{
			name: "list of tags",
			tags: []Tag{Div([]Tag{P("hello"), P("world")})},
			want: "<div><p>hello</p><p>world</p></div>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Render(tt.tags...)
			if got != tt.want {
				t.Errorf("Render() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRender_escape(t *testing.T) {
	Escape(true)
	defer Escape(false)

	tests := []struct {
		name string
		tags []Tag
		want string
	}{
		{
			name: "simple tag",
			tags: []Tag{P("<hello>")},
			want: "<p>&lt;hello&gt;</p>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Render(tt.tags...)
			if got != tt.want {
				t.Errorf("Render() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRender_indent(t *testing.T) {
	Indent(true)
	defer Indent(false)

	tests := []struct {
		name string
		tags []Tag
		want string
	}{
		{
			name: "simple tag",
			tags: []Tag{P("hello")},
			want: "<p>\nhello\n</p>\n",
		},
		{
			name: "nested tags",
			tags: []Tag{Div(P("hello"))},
			want: "<div>\n<p>\nhello\n</p>\n\n</div>\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Render(tt.tags...)
			fmt.Println(got)
			if got != tt.want {
				t.Errorf("Render() = %v, want %v", got, tt.want)
			}
		})
	}
}
