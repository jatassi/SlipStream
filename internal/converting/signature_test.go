package converting

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestTheSignatureChangesWithADriverAndNotWithDeviceOrder(t *testing.T) {
	const digest = "9b1c0f3e"
	intel := Device{Name: "Intel(R) UHD Graphics 750", Vendor: "Intel Corporation", Driver: "32.0.101.7085"}
	nvidia := Device{Name: "NVIDIA GeForce RTX 3060", Vendor: "NVIDIA", Driver: "32.0.15.6094"}
	base := sign(digest, []Device{intel, nvidia})
	if len(base) != 64 {
		t.Fatalf("sign = %q, want 64 hex characters", base)
	}
	updated := intel
	updated.Driver = "32.0.101.6987"
	renamed := intel
	renamed.Name = "Intel(R) UHD Graphics"
	for _, c := range []struct {
		name    string
		digest  string
		devices []Device
		same    bool
	}{
		{"the devices in another order", digest, []Device{nvidia, intel}, true},
		{"a device renamed", digest, []Device{renamed, nvidia}, true},
		{"a driver updated", digest, []Device{updated, nvidia}, false},
		{"a device removed", digest, []Device{intel}, false},
		{"another ffmpeg binary", "4ad27c51", []Device{intel, nvidia}, false},
		{"two drivers joined into one", digest, []Device{{Driver: "32.0.101.708532.0.15.6094"}}, false},
	} {
		if got := sign(c.digest, slices.Clone(c.devices)); (got == base) != c.same {
			t.Errorf("%s: sign = %s against %s, want same %v", c.name, got, base, c.same)
		}
	}
}

func TestTheBinaryDigestFollowsTheFileAnUpdateReplaces(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ffmpeg.exe")
	write := func(body string, mod time.Time) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, mod, mod); err != nil {
			t.Fatal(err)
		}
	}
	at := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	d := newBinaryDigest()
	write("ffmpeg 8.1.3-2", at)
	first, err := d.of(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	write("ffmpeg 8.1.3-3", at.Add(time.Hour))
	second, err := d.of(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	if first == second || len(second) != 64 {
		t.Errorf("digests %q then %q, want two different SHA-256s", first, second)
	}
}
