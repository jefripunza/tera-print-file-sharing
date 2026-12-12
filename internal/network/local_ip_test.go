package network

import (
	"net"
	"slices"
	"testing"
)

func TestFormatAccessURL(t *testing.T) {
	cases := []struct {
		ip         string
		listenAddr string
		want       string
	}{
		{ip: "192.168.1.25", listenAddr: ":80", want: "http://192.168.1.25"},
		{ip: "192.168.1.25", listenAddr: "0.0.0.0:80", want: "http://192.168.1.25"},
		{ip: "192.168.1.25", listenAddr: ":8080", want: "http://192.168.1.25:8080"},
		{ip: "10.0.0.12", listenAddr: "80", want: "http://10.0.0.12"},
	}

	for _, tc := range cases {
		if got := FormatAccessURL(tc.ip, tc.listenAddr); got != tc.want {
			t.Fatalf("FormatAccessURL(%q, %q) = %q, ingin %q", tc.ip, tc.listenAddr, got, tc.want)
		}
	}
}

func TestFilterAndOrderIPv4s(t *testing.T) {
	input := []net.IP{
		net.ParseIP("127.0.0.1"),
		net.ParseIP("169.254.10.20"),
		net.ParseIP("::1"),
		net.ParseIP("203.0.113.5"),
		net.ParseIP("192.168.1.15"),
		net.ParseIP("192.168.1.15"),
		net.ParseIP("10.10.0.4"),
	}

	got := filterAndOrderIPv4s(input)
	want := []string{"192.168.1.15", "10.10.0.4", "203.0.113.5"}
	if !slices.Equal(got, want) {
		t.Fatalf("filterAndOrderIPv4s() = %v, ingin %v", got, want)
	}
}
