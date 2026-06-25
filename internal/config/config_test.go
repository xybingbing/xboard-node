package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadMachineConfig(t *testing.T) {
	path := writeTemp(t, `
panel:
  url: "https://panel.example.com"
machine:
  machine_id: 7
  token: "machine-token"
kernel:
  type: singbox
  log_level: warn
log:
  level: debug
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.IsMachineMode() {
		t.Fatal("expected machine mode")
	}
	if cfg.Machine.MachineID != 7 {
		t.Errorf("machine_id: got %d", cfg.Machine.MachineID)
	}
	if cfg.Machine.Token != "machine-token" {
		t.Errorf("machine token: got %q", cfg.Machine.Token)
	}
	if cfg.Panel.URL != "https://panel.example.com" {
		t.Errorf("url: got %q", cfg.Panel.URL)
	}
	if cfg.Kernel.Type != "singbox" {
		t.Errorf("kernel.type: got %q", cfg.Kernel.Type)
	}
	if cfg.Log.Level != "debug" {
		t.Errorf("log.level: got %q", cfg.Log.Level)
	}
}

func TestLoadMachineDefaults(t *testing.T) {
	path := writeTemp(t, `
panel:
  url: "https://panel.example.com"
machine:
  machine_id: 1
  token: "tok"
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	expectedDir := filepath.Dir(path)
	if cfg.Kernel.ConfigDir != expectedDir {
		t.Errorf("config_dir: got %q, want %q", cfg.Kernel.ConfigDir, expectedDir)
	}
	if cfg.Kernel.GeoDataDir != expectedDir {
		t.Errorf("geo_data_dir: got %q, want %q", cfg.Kernel.GeoDataDir, expectedDir)
	}
	if cfg.Kernel.AccessLogDir != "log" {
		t.Errorf("access_log_dir: got %q, want log", cfg.Kernel.AccessLogDir)
	}
	if cfg.Node.TrackInterval != 10 {
		t.Errorf("track_interval: got %d, want 10", cfg.Node.TrackInterval)
	}
	if cfg.Node.DeviceReportInterval != 30 {
		t.Errorf("device_report_interval: got %d, want 30", cfg.Node.DeviceReportInterval)
	}
}

func TestExpandMachineNodeKeepsAccessLogDir(t *testing.T) {
	cfg := &Config{
		Kernel:  KernelConfig{ConfigDir: "/var/lib/xboard-node"},
		Machine: &MachineConfig{MachineID: 1, Token: "tok"},
	}
	cfg.setDefaultsFrom("/var/lib/xboard-node")

	nodeCfg := cfg.ExpandMachineNode(4)
	if nodeCfg.Kernel.AccessLogDir != "log" {
		t.Fatalf("access_log_dir: got %q, want log", nodeCfg.Kernel.AccessLogDir)
	}
}

func TestLoadMachineRequiresMachineID(t *testing.T) {
	path := writeTemp(t, `
panel:
  url: "https://example.com"
machine:
  token: "tok"
`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected error for missing machine_id")
	}
}

func TestLoadMachineRequiresToken(t *testing.T) {
	path := writeTemp(t, `
panel:
  url: "https://example.com"
machine:
  machine_id: 1
`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected error for missing machine token")
	}
}

func TestLoadMachineTokenEnv(t *testing.T) {
	path := writeTemp(t, `
panel:
  url: "https://example.com"
machine:
  machine_id: 2
  token_env: "TEST_MACHINE_TOKEN"
`)
	t.Setenv("TEST_MACHINE_TOKEN", "from-env")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Machine.Token != "from-env" {
		t.Errorf("machine token: got %q", cfg.Machine.Token)
	}
}

func TestLoadRootInstancesMachineOnly(t *testing.T) {
	path := writeTemp(t, `
log:
  level: "debug"
kernel:
  type: singbox
node:
  push_interval: 42
  pull_interval: 99
instances:
  - panel:
      url: "https://panel-a.example.com"
    machine:
      machine_id: 1
      token: "token-a"
  - panel:
      url: "https://panel-b.example.com"
    machine:
      machine_id: 2
      token_env: "PANEL_B_MACHINE_TOKEN"
    log:
      level: "warn"
`)
	t.Setenv("PANEL_B_MACHINE_TOKEN", "token-b")
	root, err := LoadRoot(path)
	if err != nil {
		t.Fatalf("LoadRoot: %v", err)
	}
	instances, err := root.NormalizeInstances()
	if err != nil {
		t.Fatalf("NormalizeInstances: %v", err)
	}
	if len(instances) != 2 {
		t.Fatalf("instances: got %d, want 2", len(instances))
	}
	if instances[0].Log.Level != "debug" || instances[1].Log.Level != "warn" {
		t.Fatalf("log inheritance failed: %q %q", instances[0].Log.Level, instances[1].Log.Level)
	}
	if instances[0].Kernel.Type != "singbox" || instances[1].Kernel.Type != "singbox" {
		t.Fatalf("kernel inheritance failed")
	}
	if instances[1].Machine.Token != "token-b" {
		t.Fatalf("env token: got %q", instances[1].Machine.Token)
	}
	if instances[0].InstanceID == "" || instances[0].InstanceID == instances[1].InstanceID {
		t.Fatal("expected unique instance ids")
	}
}

func TestAutoInstanceIDStableForMachine(t *testing.T) {
	cfg := &Config{
		Panel: PanelConfig{URL: "https://Panel.Example.com/"},
		Machine: &MachineConfig{
			MachineID: 9,
			Token:     "tok",
		},
	}
	cfg.setDefaultsFrom("/etc/xboard-node")
	id1, err := cfg.AutoInstanceID()
	if err != nil {
		t.Fatalf("AutoInstanceID: %v", err)
	}
	id2, err := cfg.AutoInstanceID()
	if err != nil {
		t.Fatalf("AutoInstanceID second: %v", err)
	}
	if id1 != id2 {
		t.Fatalf("ids differ: %q vs %q", id1, id2)
	}
}
