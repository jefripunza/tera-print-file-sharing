package network

import (
	"fmt"
	"net"
	"strings"
)

// LocalIPv4Addresses mengembalikan daftar alamat IPv4 LAN aktif pada perangkat ini,
// dengan prioritas alamat IPv4 private (192.168.x.x, 10.x.x.x, 172.16-31.x.x) di urutan awal.
func LocalIPv4Addresses() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}

	var candidates []net.IP
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ip := extractIP(addr)
			if ip == nil {
				continue
			}
			candidates = append(candidates, ip)
		}
	}

	return filterAndOrderIPv4s(candidates)
}

// FormatAccessURL memformat URL HTTP untuk diakses perangkat lain di jaringan lokal.
// Port 80 dihilangkan agar pengguna cukup membuka http://<ip> tanpa mengetik port.
func FormatAccessURL(ip, listenAddr string) string {
	port := extractPort(listenAddr)
	if port == "" || port == "80" {
		return fmt.Sprintf("http://%s", ip)
	}
	return fmt.Sprintf("http://%s:%s", ip, port)
}

func extractIP(addr net.Addr) net.IP {
	switch v := addr.(type) {
	case *net.IPNet:
		return v.IP
	case *net.IPAddr:
		return v.IP
	default:
		return nil
	}
}

func filterAndOrderIPv4s(ips []net.IP) []string {
	seen := make(map[string]struct{})
	var privateIPs []string
	var otherIPs []string

	for _, raw := range ips {
		ip4 := raw.To4()
		if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() || ip4.IsUnspecified() {
			continue
		}

		ipStr := ip4.String()
		if _, exists := seen[ipStr]; exists {
			continue
		}
		seen[ipStr] = struct{}{}

		if ip4.IsPrivate() {
			privateIPs = append(privateIPs, ipStr)
		} else {
			otherIPs = append(otherIPs, ipStr)
		}
	}

	return append(privateIPs, otherIPs...)
}

func extractPort(listenAddr string) string {
	trimmed := strings.TrimSpace(listenAddr)
	if trimmed == "" {
		return ""
	}
	if _, port, err := net.SplitHostPort(trimmed); err == nil {
		return port
	}
	return strings.TrimPrefix(trimmed, ":")
}
