package fleetingd

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestLandlockProblem(t *testing.T) {
	for _, abi := range []int{3, 4, 6} {
		if err := landlockProblem(abi, "6.8.0"); err != nil {
			t.Errorf("ABI %d: %v", abi, err)
		}
	}
	// Debian 12: Landlock on, but before Truncate.
	err := landlockProblem(2, "6.1.0-50-amd64")
	if err == nil {
		t.Fatal("ABI 2 accepted")
	}
	for _, want := range []string{"6.1.0-50-amd64", "ABI 2", "Linux 6.2", "vm_landlock = false"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in %q", want, err)
		}
	}
	// Built without it, or left out of lsm=.
	err = landlockProblem(0, "5.15.0")
	if err == nil || !strings.Contains(err.Error(), "no Landlock enabled") {
		t.Errorf("ABI 0: %v", err)
	}
}

// What this machine's kernel says, for the record; any answer but an
// error is fine.
func TestLandlockABIHere(t *testing.T) {
	abi, err := landlockABI()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Landlock ABI %d", abi)
}

func TestLandlockDefault(t *testing.T) {
	no := false
	if !(&InstanceGroup{}).landlock() {
		t.Error("default should use Landlock")
	}
	if (&InstanceGroup{VMLandlock: &no}).landlock() {
		t.Error("false should not")
	}
}

// vm_landlock = false: a VM restored from a template that ran with
// Landlock runs without it.
func TestEditRestoreConfigNoLandlock(t *testing.T) {
	raw := strings.ReplaceAll(snapConfig, "/img/snapshot-a.tmp", "/img/snapshot-a")
	var cfg map[string]any
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		t.Fatal(err)
	}
	err := editRestoreConfig(cfg, restoreSettings{
		TemplateDisk: "/img/snapshot-a/disk.qcow2",
		Disk:         "/vms/w/fleetingd3.img",
		Tap:          "fleetingd3",
		HostIP:       "172.16.120.13",
		Vsock:        "/tmp/fleetingd-abc/fleetingd3.vsock",
		Landlock:     []string{"/img"},
		Writable:     []string{"/vms/w"},
		NoLandlock:   true,
	})
	if err != nil {
		t.Fatal(err)
	}
	out, _ := json.Marshal(cfg)
	if !strings.Contains(string(out), `"landlock_enable":false`) || !strings.Contains(string(out), `"landlock_rules":null`) {
		t.Errorf("Landlock left on:\n%s", out)
	}
	if !strings.Contains(string(out), `"tap":"fleetingd3"`) {
		t.Errorf("the rest not edited:\n%s", out)
	}
}
