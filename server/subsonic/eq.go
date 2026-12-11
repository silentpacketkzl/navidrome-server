package subsonic

import (
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"strconv"

	"github.com/navidrome/navidrome/conf"
	"github.com/navidrome/navidrome/core/playback"
	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/server/subsonic/responses"
	"github.com/navidrome/navidrome/utils/req"
)

type eqSetPayload struct {
	Enabled      *bool             `json:"enabled"`
	Preamp       *float64          `json:"preamp"`
	ActivePreset string            `json:"activePreset"`
	Bands        []playback.EQBand `json:"bands"`
}

func (api *Router) JukeboxEQ(r *http.Request) (*responses.Subsonic, error) {
	ctx := r.Context()
	user := getUser(ctx)
	p := req.Params(r)

	if !conf.Server().Jukebox.Enabled {
		return nil, newError(responses.ErrorGeneric, "Jukebox is disabled")
	}

	if conf.Server().Jukebox.AdminOnly && !user.IsAdmin {
		return nil, newError(responses.ErrorAuthorizationFail, "Jukebox is admin only")
	}

	eq := api.playback.EQ()
	if eq == nil {
		return nil, newError(responses.ErrorGeneric, "EQ manager is unavailable")
	}

	action := p.StringOr("action", "get")
	log.Debug(ctx, "JukeboxEQ request received", "action", action)

	switch action {
	case "get", "":
		return eqResponse(eq.GetConfig(), eq.BuildMPVFilter()), nil

	case "set":
		current := eq.GetConfig()
		enabled := current.Enabled
		preamp := current.Preamp
		bands := current.Bands
		activePreset := current.ActivePreset

		// Support JSON body (POST) or query/form parameters
		if r.Body != nil && r.ContentLength > 0 {
			bodyBytes, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
			if err == nil && len(bodyBytes) > 0 {
				var payload eqSetPayload
				if jsonErr := json.Unmarshal(bodyBytes, &payload); jsonErr == nil {
					if payload.Enabled != nil {
						enabled = *payload.Enabled
					}
					if payload.Preamp != nil {
						preamp = *payload.Preamp
					}
					if len(payload.Bands) > 0 {
						bands = payload.Bands
					}
					if payload.ActivePreset != "" {
						activePreset = payload.ActivePreset
					} else {
						activePreset = "Custom"
					}
				}
			}
		}

		if b, err := p.Bool("enabled"); err == nil {
			enabled = b
		}
		if prStr, err := p.String("preamp"); err == nil {
			if pr, err := strconv.ParseFloat(prStr, 64); err == nil {
				preamp = pr
			}
		}
		if bandsJSON, err := p.String("bands"); err == nil && bandsJSON != "" {
			var parsed []playback.EQBand
			if jsonErr := json.Unmarshal([]byte(bandsJSON), &parsed); jsonErr != nil {
				return nil, newError(responses.ErrorMissingParameter, "invalid bands JSON: %s", jsonErr)
			}
			bands = parsed
		}
		if ap, err := p.String("activePreset"); err == nil && ap != "" {
			activePreset = ap
		}

		updated := eq.SetConfig(enabled, preamp, bands, activePreset)
		if err := api.playback.ApplyEQToActiveDevices(ctx); err != nil {
			log.Warn(ctx, "Failed to apply EQ to active mpv device", err)
		}
		return eqResponse(updated, eq.BuildMPVFilter()), nil

	case "setPreset":
		presetName, err := p.String("preset")
		if err != nil {
			return nil, newError(responses.ErrorMissingParameter, "missing parameter preset")
		}
		updated, err := eq.ApplyPreset(presetName)
		if err != nil {
			return nil, newError(responses.ErrorDataNotFound, "%s", err.Error())
		}
		if err := api.playback.ApplyEQToActiveDevices(ctx); err != nil {
			log.Warn(ctx, "Failed to apply EQ preset to active mpv device", err)
		}
		return eqResponse(updated, eq.BuildMPVFilter()), nil

	case "savePreset":
		presetName, err := p.String("preset")
		if err != nil {
			return nil, newError(responses.ErrorMissingParameter, "missing parameter preset")
		}
		updated, err := eq.SavePreset(presetName)
		if err != nil {
			return nil, newError(responses.ErrorGeneric, "%s", err.Error())
		}
		return eqResponse(updated, eq.BuildMPVFilter()), nil

	case "deletePreset":
		presetName, err := p.String("preset")
		if err != nil {
			return nil, newError(responses.ErrorMissingParameter, "missing parameter preset")
		}
		updated, err := eq.DeletePreset(presetName)
		if err != nil {
			return nil, newError(responses.ErrorGeneric, "%s", err.Error())
		}
		return eqResponse(updated, eq.BuildMPVFilter()), nil

	case "reset":
		updated := eq.Reset()
		if err := api.playback.ApplyEQToActiveDevices(ctx); err != nil {
			log.Warn(ctx, "Failed to reset EQ on active mpv device", err)
		}
		return eqResponse(updated, eq.BuildMPVFilter()), nil

	default:
		return nil, newError(responses.ErrorMissingParameter, "Unknown jukeboxEQ action: %s", action)
	}
}

func eqResponse(cfg playback.EQConfig, filter string) *responses.Subsonic {
	resp := newResponse()
	bands := make([]responses.JukeboxEQBand, len(cfg.Bands))
	for i, b := range cfg.Bands {
		bands[i] = responses.JukeboxEQBand{
			Id:      b.ID,
			Enabled: b.Enabled,
			Type:    string(b.Type),
			Freq:    b.Freq,
			Gain:    b.Gain,
			Q:       b.Q,
		}
	}

	presetNames := make([]string, 0, len(cfg.Presets))
	for name := range cfg.Presets {
		presetNames = append(presetNames, name)
	}
	sort.Slice(presetNames, func(i, j int) bool {
		pi := cfg.Presets[presetNames[i]]
		pj := cfg.Presets[presetNames[j]]
		if pi.BuiltIn != pj.BuiltIn {
			return pi.BuiltIn
		}
		return pi.Name < pj.Name
	})

	presets := make([]responses.JukeboxEQPreset, 0, len(presetNames))
	for _, name := range presetNames {
		p := cfg.Presets[name]
		pb := make([]responses.JukeboxEQBand, len(p.Bands))
		for i, b := range p.Bands {
			pb[i] = responses.JukeboxEQBand{
				Id:      b.ID,
				Enabled: b.Enabled,
				Type:    string(b.Type),
				Freq:    b.Freq,
				Gain:    b.Gain,
				Q:       b.Q,
			}
		}
		presets = append(presets, responses.JukeboxEQPreset{
			Name:    p.Name,
			BuiltIn: p.BuiltIn,
			Preamp:  p.Preamp,
			Bands:   pb,
		})
	}

	resp.JukeboxEQ = &responses.JukeboxEQ{
		Enabled:      cfg.Enabled,
		Preamp:       cfg.Preamp,
		ActivePreset: cfg.ActivePreset,
		Filter:       filter,
		Bands:        bands,
		Presets:      presets,
	}
	return resp
}
