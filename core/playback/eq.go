package playback

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/navidrome/navidrome/conf"
	"github.com/navidrome/navidrome/log"
)

type EQFilterType string

const (
	EQFilterPeaking   EQFilterType = "peaking"
	EQFilterLowShelf  EQFilterType = "lowshelf"
	EQFilterHighShelf EQFilterType = "highshelf"
	EQFilterLowPass   EQFilterType = "lowpass"
	EQFilterHighPass  EQFilterType = "highpass"
)

type EQBand struct {
	ID      int          `json:"id"`
	Enabled bool         `json:"enabled"`
	Type    EQFilterType `json:"type"`
	Freq    float64      `json:"freq"`
	Gain    float64      `json:"gain"`
	Q       float64      `json:"q"`
}

type EQPreset struct {
	Name    string   `json:"name"`
	BuiltIn bool     `json:"builtIn"`
	Preamp  float64  `json:"preamp"`
	Bands   []EQBand `json:"bands"`
}

type EQConfig struct {
	Enabled      bool                `json:"enabled"`
	Preamp       float64             `json:"preamp"`
	ActivePreset string              `json:"activePreset"`
	Bands        []EQBand            `json:"bands"`
	Presets      map[string]EQPreset `json:"presets"`
}

type EQManager struct {
	mu       sync.RWMutex
	config   EQConfig
	filePath string
}

func NewEQManager() *EQManager {
	dataFolder := conf.Server().DataFolder.String()
	if dataFolder == "" {
		dataFolder = "."
	}
	m := &EQManager{
		config:   defaultEQConfig(),
		filePath: filepath.Join(dataFolder, "eq_config.json"),
	}
	m.load()
	return m
}

func defaultBands() []EQBand {
	return []EQBand{
		{ID: 1, Enabled: true, Type: EQFilterLowShelf, Freq: 80, Gain: 0, Q: 0.71},
		{ID: 2, Enabled: true, Type: EQFilterPeaking, Freq: 250, Gain: 0, Q: 1.2},
		{ID: 3, Enabled: true, Type: EQFilterPeaking, Freq: 1000, Gain: 0, Q: 1.2},
		{ID: 4, Enabled: true, Type: EQFilterPeaking, Freq: 3500, Gain: 0, Q: 1.4},
		{ID: 5, Enabled: true, Type: EQFilterPeaking, Freq: 8000, Gain: 0, Q: 1.4},
		{ID: 6, Enabled: true, Type: EQFilterHighShelf, Freq: 12000, Gain: 0, Q: 0.71},
	}
}

func builtInPresets() map[string]EQPreset {
	return map[string]EQPreset{
		"Flat": {
			Name:    "Flat",
			BuiltIn: true,
			Preamp:  0,
			Bands:   defaultBands(),
		},
		"ELAC Carina BS243.4": {
			Name:    "ELAC Carina BS243.4",
			BuiltIn: true,
			Preamp:  -3.5,
			Bands: []EQBand{
				{ID: 1, Enabled: true, Type: EQFilterHighPass, Freq: 55.9, Gain: 0, Q: 1.40},
				{ID: 2, Enabled: true, Type: EQFilterPeaking, Freq: 102.5, Gain: -2.9, Q: 0.89},
				{ID: 3, Enabled: true, Type: EQFilterPeaking, Freq: 377.8, Gain: 1.2, Q: 3.43},
				{ID: 4, Enabled: true, Type: EQFilterPeaking, Freq: 1181.1, Gain: 0.9, Q: 4.64},
				{ID: 5, Enabled: true, Type: EQFilterPeaking, Freq: 2110.8, Gain: -1.4, Q: 3.28},
				{ID: 6, Enabled: true, Type: EQFilterPeaking, Freq: 2781.5, Gain: 3.65, Q: 2.14},
				{ID: 7, Enabled: true, Type: EQFilterPeaking, Freq: 3632.7, Gain: -3.5, Q: 4.14},
				{ID: 8, Enabled: true, Type: EQFilterPeaking, Freq: 10839.3, Gain: 2.45, Q: 1.64},
			},
		},
		"Bass Boost": {
			Name:    "Bass Boost",
			BuiltIn: true,
			Preamp:  -4.5,
			Bands: []EQBand{
				{ID: 1, Enabled: true, Type: EQFilterLowShelf, Freq: 85, Gain: 4.0, Q: 0.71},
				{ID: 2, Enabled: true, Type: EQFilterPeaking, Freq: 102.5, Gain: -0.5, Q: 0.89},
				{ID: 3, Enabled: true, Type: EQFilterPeaking, Freq: 377.8, Gain: 1.2, Q: 3.43},
				{ID: 4, Enabled: true, Type: EQFilterPeaking, Freq: 1181.1, Gain: 0.9, Q: 4.64},
				{ID: 5, Enabled: true, Type: EQFilterPeaking, Freq: 2110.8, Gain: -1.4, Q: 3.28},
				{ID: 6, Enabled: true, Type: EQFilterPeaking, Freq: 2781.5, Gain: 3.65, Q: 2.14},
				{ID: 7, Enabled: true, Type: EQFilterPeaking, Freq: 3632.7, Gain: -3.5, Q: 4.14},
				{ID: 8, Enabled: true, Type: EQFilterPeaking, Freq: 10839.3, Gain: 2.45, Q: 1.64},
			},
		},
		"Warm": {
			Name:    "Warm",
			BuiltIn: true,
			Preamp:  -4.0,
			Bands: []EQBand{
				{ID: 1, Enabled: true, Type: EQFilterLowShelf, Freq: 110, Gain: 2.0, Q: 0.71},
				{ID: 2, Enabled: true, Type: EQFilterPeaking, Freq: 102.5, Gain: -1.5, Q: 0.89},
				{ID: 3, Enabled: true, Type: EQFilterPeaking, Freq: 377.8, Gain: 1.5, Q: 3.43},
				{ID: 4, Enabled: true, Type: EQFilterPeaking, Freq: 1181.1, Gain: 0.9, Q: 4.64},
				{ID: 5, Enabled: true, Type: EQFilterPeaking, Freq: 2110.8, Gain: -1.6, Q: 3.28},
				{ID: 6, Enabled: true, Type: EQFilterPeaking, Freq: 2781.5, Gain: 3.2, Q: 2.14},
				{ID: 7, Enabled: true, Type: EQFilterPeaking, Freq: 3632.7, Gain: -3.8, Q: 4.14},
				{ID: 8, Enabled: true, Type: EQFilterPeaking, Freq: 10839.3, Gain: 0.5, Q: 1.64},
			},
		},
		"Vocal": {
			Name:    "Vocal",
			BuiltIn: true,
			Preamp:  -4.5,
			Bands: []EQBand{
				{ID: 1, Enabled: true, Type: EQFilterHighPass, Freq: 55.9, Gain: 0, Q: 1.40},
				{ID: 2, Enabled: true, Type: EQFilterPeaking, Freq: 102.5, Gain: -3.5, Q: 0.89},
				{ID: 3, Enabled: true, Type: EQFilterPeaking, Freq: 377.8, Gain: 1.0, Q: 3.43},
				{ID: 4, Enabled: true, Type: EQFilterPeaking, Freq: 1181.1, Gain: 2.5, Q: 2.20},
				{ID: 5, Enabled: true, Type: EQFilterPeaking, Freq: 2110.8, Gain: -0.8, Q: 3.28},
				{ID: 6, Enabled: true, Type: EQFilterPeaking, Freq: 2781.5, Gain: 4.2, Q: 1.80},
				{ID: 7, Enabled: true, Type: EQFilterPeaking, Freq: 3632.7, Gain: -3.0, Q: 4.14},
				{ID: 8, Enabled: true, Type: EQFilterPeaking, Freq: 10839.3, Gain: 2.0, Q: 1.64},
			},
		},
		"Treble Boost": {
			Name:    "Treble Boost",
			BuiltIn: true,
			Preamp:  -4.5,
			Bands: []EQBand{
				{ID: 1, Enabled: true, Type: EQFilterHighPass, Freq: 55.9, Gain: 0, Q: 1.40},
				{ID: 2, Enabled: true, Type: EQFilterPeaking, Freq: 102.5, Gain: -2.9, Q: 0.89},
				{ID: 3, Enabled: true, Type: EQFilterPeaking, Freq: 377.8, Gain: 1.2, Q: 3.43},
				{ID: 4, Enabled: true, Type: EQFilterPeaking, Freq: 1181.1, Gain: 0.9, Q: 4.64},
				{ID: 5, Enabled: true, Type: EQFilterPeaking, Freq: 2110.8, Gain: -1.4, Q: 3.28},
				{ID: 6, Enabled: true, Type: EQFilterPeaking, Freq: 2781.5, Gain: 3.65, Q: 2.14},
				{ID: 7, Enabled: true, Type: EQFilterPeaking, Freq: 6500.0, Gain: 2.0, Q: 1.20},
				{ID: 8, Enabled: true, Type: EQFilterPeaking, Freq: 10839.3, Gain: 4.2, Q: 1.40},
			},
		},
		"Harman Target": {
			Name:    "Harman Target",
			BuiltIn: true,
			Preamp:  -4.5,
			Bands: []EQBand{
				{ID: 1, Enabled: true, Type: EQFilterLowShelf, Freq: 95, Gain: 3.5, Q: 0.71},
				{ID: 2, Enabled: true, Type: EQFilterPeaking, Freq: 102.5, Gain: -2.2, Q: 0.89},
				{ID: 3, Enabled: true, Type: EQFilterPeaking, Freq: 377.8, Gain: 1.2, Q: 3.43},
				{ID: 4, Enabled: true, Type: EQFilterPeaking, Freq: 1181.1, Gain: 0.9, Q: 4.64},
				{ID: 5, Enabled: true, Type: EQFilterPeaking, Freq: 2110.8, Gain: -1.4, Q: 3.28},
				{ID: 6, Enabled: true, Type: EQFilterPeaking, Freq: 2781.5, Gain: 4.0, Q: 2.14},
				{ID: 7, Enabled: true, Type: EQFilterPeaking, Freq: 3632.7, Gain: -3.5, Q: 4.14},
				{ID: 8, Enabled: true, Type: EQFilterPeaking, Freq: 10839.3, Gain: 1.5, Q: 1.64},
			},
		},
	}
}

func defaultEQConfig() EQConfig {
	return EQConfig{
		Enabled:      false,
		Preamp:       0,
		ActivePreset: "Flat",
		Bands:        defaultBands(),
		Presets:      builtInPresets(),
	}
}

func clampFloat(val, minVal, maxVal float64) float64 {
	if math.IsNaN(val) || math.IsInf(val, 0) {
		return minVal
	}
	if val < minVal {
		return minVal
	}
	if val > maxVal {
		return maxVal
	}
	return val
}

func sanitizeBand(b EQBand, idx int) EQBand {
	if b.ID <= 0 {
		b.ID = idx + 1
	}
	switch b.Type {
	case EQFilterPeaking, EQFilterLowShelf, EQFilterHighShelf, EQFilterLowPass, EQFilterHighPass:
	default:
		b.Type = EQFilterPeaking
	}
	b.Freq = clampFloat(b.Freq, 20, 20000)
	b.Gain = clampFloat(b.Gain, -24, 24)
	if b.Q <= 0 {
		b.Q = 1.0
	}
	b.Q = clampFloat(b.Q, 0.1, 18.0)
	return b
}

func cloneEQConfig(cfg EQConfig) EQConfig {
	out := cfg
	out.Bands = make([]EQBand, len(cfg.Bands))
	copy(out.Bands, cfg.Bands)
	out.Presets = make(map[string]EQPreset, len(cfg.Presets))
	for k, p := range cfg.Presets {
		cp := p
		cp.Bands = make([]EQBand, len(p.Bands))
		copy(cp.Bands, p.Bands)
		out.Presets[k] = cp
	}
	return out
}

func (m *EQManager) GetConfig() EQConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return cloneEQConfig(m.config)
}

func (m *EQManager) SetConfig(enabled bool, preamp float64, bands []EQBand, activePreset string) EQConfig {
	m.mu.Lock()
	m.config.Enabled = enabled
	m.config.Preamp = clampFloat(preamp, -24, 12)
	if len(bands) > 0 {
		sanitized := make([]EQBand, len(bands))
		for i, b := range bands {
			sanitized[i] = sanitizeBand(b, i)
		}
		m.config.Bands = sanitized
	}
	if activePreset != "" {
		m.config.ActivePreset = activePreset
	} else {
		m.config.ActivePreset = "Custom"
	}
	m.saveLocked()
	out := cloneEQConfig(m.config)
	m.mu.Unlock()
	return out
}

func (m *EQManager) ApplyPreset(name string) (EQConfig, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	preset, ok := m.config.Presets[name]
	if !ok {
		return EQConfig{}, fmt.Errorf("preset %q not found", name)
	}
	m.config.Enabled = name != "Flat"
	m.config.Preamp = clampFloat(preset.Preamp, -24, 12)
	m.config.ActivePreset = preset.Name
	m.config.Bands = make([]EQBand, len(preset.Bands))
	for i, b := range preset.Bands {
		m.config.Bands[i] = sanitizeBand(b, i)
	}
	m.saveLocked()
	return cloneEQConfig(m.config), nil
}

func (m *EQManager) SavePreset(name string) (EQConfig, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return EQConfig{}, fmt.Errorf("preset name cannot be empty")
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	if existing, ok := m.config.Presets[name]; ok && existing.BuiltIn {
		return EQConfig{}, fmt.Errorf("cannot overwrite built-in preset %q", name)
	}
	bandsCopy := make([]EQBand, len(m.config.Bands))
	copy(bandsCopy, m.config.Bands)
	m.config.Presets[name] = EQPreset{
		Name:    name,
		BuiltIn: false,
		Preamp:  m.config.Preamp,
		Bands:   bandsCopy,
	}
	m.config.ActivePreset = name
	m.saveLocked()
	return cloneEQConfig(m.config), nil
}

func (m *EQManager) DeletePreset(name string) (EQConfig, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	existing, ok := m.config.Presets[name]
	if !ok {
		return EQConfig{}, fmt.Errorf("preset %q not found", name)
	}
	if existing.BuiltIn {
		return EQConfig{}, fmt.Errorf("cannot delete built-in preset %q", name)
	}
	delete(m.config.Presets, name)
	if m.config.ActivePreset == name {
		m.config.ActivePreset = "Custom"
	}
	m.saveLocked()
	return cloneEQConfig(m.config), nil
}

func (m *EQManager) Reset() EQConfig {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.config.Enabled = false
	m.config.Preamp = 0
	m.config.ActivePreset = "Flat"
	m.config.Bands = defaultBands()
	m.saveLocked()
	return cloneEQConfig(m.config)
}

// BuildMPVFilter builds an mpv "af" property string using FFmpeg lavfi filters.
// Returns "" when bypassed or flat (bit-perfect playback).
func (m *EQManager) BuildMPVFilter() string {
	m.mu.RLock()
	cfg := cloneEQConfig(m.config)
	m.mu.RUnlock()

	return BuildMPVFilterFromConfig(cfg)
}

func BuildMPVFilterFromConfig(cfg EQConfig) string {
	if !cfg.Enabled {
		return ""
	}

	var filters []string
	if math.Abs(cfg.Preamp) >= 0.05 {
		filters = append(filters, fmt.Sprintf("volume=volume=%.2fdB", cfg.Preamp))
	}

	for _, b := range cfg.Bands {
		if !b.Enabled {
			continue
		}
		switch b.Type {
		case EQFilterPeaking:
			if math.Abs(b.Gain) < 0.05 {
				continue
			}
			filters = append(filters, fmt.Sprintf("equalizer=f=%.1f:t=q:w=%.3f:g=%.2f", b.Freq, b.Q, b.Gain))
		case EQFilterLowShelf:
			if math.Abs(b.Gain) < 0.05 {
				continue
			}
			filters = append(filters, fmt.Sprintf("lowshelf=f=%.1f:t=q:w=%.3f:g=%.2f", b.Freq, b.Q, b.Gain))
		case EQFilterHighShelf:
			if math.Abs(b.Gain) < 0.05 {
				continue
			}
			filters = append(filters, fmt.Sprintf("highshelf=f=%.1f:t=q:w=%.3f:g=%.2f", b.Freq, b.Q, b.Gain))
		case EQFilterLowPass:
			filters = append(filters, fmt.Sprintf("lowpass=f=%.1f:t=q:w=%.3f", b.Freq, b.Q))
		case EQFilterHighPass:
			filters = append(filters, fmt.Sprintf("highpass=f=%.1f:t=q:w=%.3f", b.Freq, b.Q))
		}
	}

	if len(filters) == 0 {
		return ""
	}
	return "lavfi=[" + strings.Join(filters, ",") + "]"
}

func (m *EQManager) load() {
	data, err := os.ReadFile(m.filePath)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Warn("Could not read EQ config file", "path", m.filePath, err)
		}
		return
	}
	var loaded EQConfig
	if err := json.Unmarshal(data, &loaded); err != nil {
		log.Warn("Could not parse EQ config file", "path", m.filePath, err)
		return
	}
	m.config.Enabled = loaded.Enabled
	m.config.Preamp = clampFloat(loaded.Preamp, -24, 12)
	if loaded.ActivePreset != "" {
		m.config.ActivePreset = loaded.ActivePreset
	}
	if len(loaded.Bands) > 0 {
		m.config.Bands = make([]EQBand, len(loaded.Bands))
		for i, b := range loaded.Bands {
			m.config.Bands[i] = sanitizeBand(b, i)
		}
	}
	// Preserve built-in presets and merge user presets
	merged := builtInPresets()
	for name, p := range loaded.Presets {
		if _, isBuiltIn := merged[name]; !isBuiltIn {
			p.BuiltIn = false
			merged[name] = p
		}
	}
	m.config.Presets = merged
}

func (m *EQManager) saveLocked() {
	if err := os.MkdirAll(filepath.Dir(m.filePath), 0o755); err != nil {
		log.Warn("Could not create EQ config directory", "path", m.filePath, err)
		return
	}
	data, err := json.MarshalIndent(m.config, "", "  ")
	if err != nil {
		log.Warn("Could not serialize EQ config", err)
		return
	}
	if err := os.WriteFile(m.filePath, data, 0o600); err != nil {
		log.Warn("Could not write EQ config file", "path", m.filePath, err)
	}
}
