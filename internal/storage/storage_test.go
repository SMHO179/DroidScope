package storage

import (
	"context"
	"strings"
	"testing"
)

func TestParseDF(t *testing.T) {
	raw := "Filesystem       1K-blocks     Used Available Use% Mounted on\n/dev/block/dm-46  52000752 30231736  21637944  59% /data/user/0\n"
	info, err := ParseDF(raw)
	if err != nil {
		t.Fatal(err)
	}
	if *info.TotalBytes != 52000752*1024 || *info.UsedBytes != 30231736*1024 || info.MountPoint != "/data/user/0" {
		t.Fatalf("ParseDF = %+v", info)
	}
	if _, err := ParseDF("garbage\n"); err == nil {
		t.Fatal("want error for garbage")
	}
}

type fakeRunner struct{ out string }

func (f *fakeRunner) Run(_ context.Context, args ...string) (string, error) {
	if strings.Contains(strings.Join(args, " "), "/data/user/0") {
		return f.out, nil
	}
	return "", context.DeadlineExceeded // simulate restriction on first probe
}

func TestGetFallback(t *testing.T) {
	r := &fakeRunner{out: "Filesystem 1K-blocks Used Available Use% Mounted on\n/dev/x 1000 500 500 50% /data/user/0\n"}
	info, err := NewService(r).Get(context.Background(), "SER")
	if err != nil {
		t.Fatal(err)
	}
	if *info.TotalBytes != 1000*1024 {
		t.Fatalf("info = %+v", info)
	}
}
