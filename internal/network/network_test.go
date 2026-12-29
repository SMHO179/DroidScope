package network

import "testing"

const ipAddr = `1: lo: <LOOPBACK,UP> mtu 65536 state UNKNOWN group default
    inet 127.0.0.1/8 scope host lo
2: wlan0: <BROADCAST,MULTICAST> mtu 1500 state DOWN group default
    link/ether aa:bb:cc:dd:ee:ff
    inet6 fe80::1/64 scope link
`

func TestParseIPAddr(t *testing.T) {
	ifs := ParseIPAddr(ipAddr)
	if len(ifs) != 2 || ifs[0].Name != "lo" || ifs[0].State != "UNKNOWN" || len(ifs[0].IPv4) != 1 {
		t.Fatalf("ifs = %+v", ifs)
	}
	if len(ifs[1].IPv6) != 1 {
		t.Fatalf("wlan ipv6 = %+v", ifs[1])
	}
	if len(ParseIPAddr("")) != 0 {
		t.Fatal("empty should yield none")
	}
}

func TestParseWiFiState(t *testing.T) {
	if got := ParseWiFiState("WifiState 0\n"); got != "disabled" {
		t.Fatalf("0 = %q", got)
	}
	if got := ParseWiFiState("WifiState 3\n"); got != "enabled" {
		t.Fatalf("3 = %q", got)
	}
	if got := ParseWiFiState("nothing\nWi-Fi is disabled\n"); got != "disabled" {
		t.Fatalf("fallback = %q", got)
	}
	if got := ParseWiFiState(""); got != "" {
		t.Fatalf("empty = %q", got)
	}
}
