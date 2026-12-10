package main

import "testing"

func TestBanner(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"phiên bản 0.1", "0.1", "GoLib v0.1"},
		{"phiên bản 1.2.3", "1.2.3", "GoLib v1.2.3"},
		{"rỗng", "", "GoLib v"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := banner(c.in); got != c.want {
				t.Errorf("banner(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}
