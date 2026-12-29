package device

import "testing"

func TestParseGetpropAndInfo(t *testing.T) {
	props := ParseGetprop("[ro.product.manufacturer]: [samsung]\n[ro.product.model]: [SM-XXXXX]\n[ro.build.version.sdk]: [33]\n[ro.product.cpu.abilist]: [arm64-v8a,armeabi-v7a]\n[ro.serialno]: [SER123]\nnoise line\n")
	info := InfoFromProps(props)
	if info.Manufacturer != "samsung" || info.Model != "SM-XXXXX" || info.SDKVersion == nil || *info.SDKVersion != 33 {
		t.Fatalf("info = %+v", info)
	}
	// missing props stay empty/nil (unavailable, not zero)
	empty := InfoFromProps(map[string]string{})
	if empty.Manufacturer != "" || empty.SDKVersion != nil {
		t.Fatalf("empty info = %+v", empty)
	}
}

func TestParseWM(t *testing.T) {
	if got := ParseWMSize("Physical size: 720x1600\nOverride size: 1080x2400\n"); got != "1080x2400" {
		t.Fatalf("override size = %q", got)
	}
	if got := ParseWMSize("Physical size: 720x1600\n"); got != "720x1600" {
		t.Fatalf("size = %q", got)
	}
	if got := ParseWMDensity("Physical density: 280\n"); got != "280" {
		t.Fatalf("density = %q", got)
	}
	if got := ParseWMDensity("Physical density: 280\nOverride density: 320\n"); got != "320" {
		t.Fatalf("override density = %q", got)
	}
}
