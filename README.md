<a href="https://www.navidrome.org"><img src="resources/logo-192x192.png" alt="Navidrome logo" title="navidrome" align="right" height="60px" /></a>

# Navidrome Server — Custom Jukebox Parametric EQ Edition

A customized build of [Navidrome](https://github.com/navidrome/navidrome) with a **real-time server-side Parametric Equalizer** integrated into **Jukebox mode (`mpv` → DAC → Amp → Speaker)**, controllable from iOS (**[SubMusic](https://github.com/silentpacketkzl/subsonic_cast)**) and any web browser.

---

## Custom Features Added

### 1. Live `mpv` Parametric Equalizer (`core/playback/eq.go`)
- Applies FFmpeg `lavfi` audio filters directly in `mpv` over JSON IPC (`af` property) before output to your DAC—compatible with **WASAPI Exclusive** and bit-perfect bypass when disabled/flat.
- **Preamp**: `-24 dB` to `+12 dB` (`volume=volume=XdB`).
- **Parametric Bands** (6 default bands, customizable):
  - Filter types: `peaking` (`equalizer`), `lowshelf`, `highshelf`, `lowpass`, `highpass`.
  - Per-band controls: **Enabled**, **Frequency** (`20 Hz – 20 kHz`), **Gain** (`-24 dB – +24 dB`), and **Q-Factor** (`0.1 – 18.0`).
- **Live Updates**: Changing any band, preamp, or preset updates the currently playing `mpv` track immediately without restarting playback, and is automatically applied on track transitions.
- **Presets & Persistence**:
  - Built-in presets: `Flat`, `Bass Boost`, `Warm`, `Vocal`, `Treble Boost`, `Harman Target`.
  - Create, save, and delete custom presets.
  - Persisted automatically to `<DataFolder>/eq_config.json`.

### 2. Subsonic EQ API (`server/subsonic/eq.go`)
- **`/rest/jukeboxEQ.view`** (uses standard Subsonic auth & Jukebox permissions):
  - `action=get` — returns current EQ state, active `mpv` filter string, bands, and presets.
  - `action=set` — updates `enabled`, `preamp`, `activePreset`, and `bands` (via JSON `POST` body or query params) and applies live to `mpv`.
  - `action=setPreset&preset=<name>` — applies a built-in or custom preset live.
  - `action=savePreset&preset=<name>` — saves current settings as a custom preset.
  - `action=deletePreset&preset=<name>` — deletes a custom preset.
  - `action=reset` — resets EQ to `Flat` and bypasses `mpv` filter (`af=""`).
- **`/rest/jukeboxControl.view`**:
  - Added `action=setEQPreset&preset=<name>` for quick preset switching from standard Jukebox clients.

### 3. Mobile-Friendly Web EQ UI (`server/eq_ui.html`)
- Hosted directly at **`/eq`** (e.g., `http://<server-ip>:4533/eq`).
- Dark-mode, touch-friendly interface with live frequency response curve, Preamp slider, Presets, per-band sliders, and active `mpv` filter preview.

---

## Upstream Navidrome Features
- Handles large music collections with low resource usage.
- Streams and transcodes virtually any audio format.
- Multi-user support, smart playlists, lyrics (`ttml`, `lrc`, `elrc`, `srt`), and full Subsonic / OpenSubsonic API compatibility.
- Modern Material UI Web interface at `/app/`.

---

## Building from Source (Windows)

### Prerequisites
- **Go 1.27+** with **CGO enabled** (`gcc` / MinGW-w64 UCRT, e.g. WinLibs installed in a space-free path like `F:\mingw64`).
- **Node.js / Bun** (to build the React Web UI in `ui/build/`).
- **`mpv`** available in `PATH` (or configured via `MPVPath`) and `Jukebox.Enabled = true` in your Navidrome config.

### Build Steps
```powershell
# 1. Build the Web UI
cd ui
bun install --ignore-scripts
bun run build
cd ..

# 2. Run EQ & Playback tests
$env:CGO_ENABLED = "1"
go test -v ./core/playback/...

# 3. Build navidrome.exe
go build -tags="netgo,sqlite_fts5" -o navidrome.exe .
```

---

## Companion iOS Client
- **[SubMusic (iOS)](https://github.com/silentpacketkzl/subsonic_cast)** — native SwiftUI Subsonic & Jukebox client with built-in **Parametric EQ** and **Signal Path** support for this server.
