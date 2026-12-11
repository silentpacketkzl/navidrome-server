package playback

import (
	"testing"
)

func TestBuildMPVFilterFromConfig(t *testing.T) {
	cfg := defaultEQConfig()
	if got := BuildMPVFilterFromConfig(cfg); got != "" {
		t.Fatalf("expected empty filter when disabled, got %q", got)
	}

	cfg.Enabled = true
	if got := BuildMPVFilterFromConfig(cfg); got != "" {
		t.Fatalf("expected empty filter when all bands flat, got %q", got)
	}

	cfg.Preamp = -3.0
	cfg.Bands[0].Gain = 4.5
	cfg.Bands[2].Gain = -2.0
	got := BuildMPVFilterFromConfig(cfg)
	want := "lavfi=[volume=volume=-3.00dB,lowshelf=f=80.0:t=q:w=0.710:g=4.50,equalizer=f=1000.0:t=q:w=1.200:g=-2.00]"
	if got != want {
		t.Fatalf("filter mismatch:\n got: %s\nwant: %s", got, want)
	}
}

func TestEQManagerPresetsAndPersistence(t *testing.T) {
	dir := t.TempDir()
	m := &EQManager{
		config:   defaultEQConfig(),
		filePath: dir + "/eq_config.json",
	}

	cfg, err := m.ApplyPreset("Bass Boost")
	if err != nil {
		t.Fatalf("ApplyPreset failed: %v", err)
	}
	if !cfg.Enabled || cfg.ActivePreset != "Bass Boost" || cfg.Preamp != -3.0 {
		t.Fatalf("unexpected preset config: %+v", cfg)
	}

	if _, err := m.SavePreset("My DAC"); err != nil {
		t.Fatalf("SavePreset failed: %v", err)
	}

	m2 := &EQManager{
		config:   defaultEQConfig(),
		filePath: dir + "/eq_config.json",
	}
	m2.load()
	loaded := m2.GetConfig()
	if loaded.ActivePreset != "My DAC" {
		t.Fatalf("expected persisted ActivePreset 'My DAC', got %q", loaded.ActivePreset)
	}
	if _, ok := loaded.Presets["My DAC"]; !ok {
		t.Fatalf("expected persisted custom preset 'My DAC'")
	}

	if _, err := m2.DeletePreset("Flat"); err == nil {
		t.Fatalf("expected error deleting built-in preset")
	}
	if _, err := m2.DeletePreset("My DAC"); err != nil {
		t.Fatalf("DeletePreset failed: %v", err)
	}
}
