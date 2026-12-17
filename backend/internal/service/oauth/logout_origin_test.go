package oauth

import "testing"

func TestURLOriginRejectsUnsafeURLForms(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{name: "userinfo_rejected", raw: "https://user:pass@app.example.com/cb", want: ""},
		{name: "non_http_scheme_rejected", raw: "ftp://app.example.com/cb", want: ""},
		{name: "javascript_scheme_rejected", raw: "javascript:alert(1)", want: ""},
		{name: "missing_host_rejected", raw: "https:///cb", want: ""},
		{name: "valid_http_normalized", raw: "HTTPS://App.Example.com/cb", want: "https://app.example.com"},
		{name: "valid_http_with_port", raw: "http://localhost:8080/cb", want: "http://localhost:8080"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := urlOrigin(tc.raw); got != tc.want {
				t.Fatalf("urlOrigin(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}
