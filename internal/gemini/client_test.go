package gemini

import "testing"

func TestCleanGeneratedHTML(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{
			name: "plain html document",
			raw:  "<!DOCTYPE html><html><body><h1>Hi</h1></body></html>",
			want: "<!DOCTYPE html><html><body><h1>Hi</h1></body></html>",
		},
		{
			name: "markdown fenced html",
			raw:  "```html\n<!DOCTYPE html><html><body><p>Hello</p></body></html>\n```",
			want: "<!DOCTYPE html><html><body><p>Hello</p></body></html>",
		},
		{
			name:    "non-html text",
			raw:     "Here is a plain text explanation without HTML tags.",
			wantErr: true,
		},
		{
			name:    "empty output",
			raw:     "   \n\t ",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := cleanGeneratedHTML(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (output: %q)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
