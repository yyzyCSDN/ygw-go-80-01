package main

import (
	"net/http"

	"bridgecontrol/internal/match"
	"bridgecontrol/internal/model"
)

type moveRequest struct {
	Bridge model.BridgeID `json:"bridge"`
	Target model.DoorHeight `json:"target"`
}

type calibrateRequest struct {
	Aircraft model.AircraftType `json:"aircraft"`
	Offset   model.DoorHeight `json:"offset"`
}

type transitionRequest struct {
	Bridge model.BridgeID  `json:"bridge"`
	From   model.BridgeState `json:"from"`
	To     model.BridgeState `json:"to"`
}

func (a *Application) handleMove(w http.ResponseWriter, r *http.Request) {
	var req moveRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if err := a.bridges.Move(r.Context(), req.Bridge, req.Target); err != nil {
		respondError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bridge": req.Bridge, "target": req.Target})
}

func (a *Application) handleTelemetry(w http.ResponseWriter, r *http.Request) {
	items := a.bridges.TelemetryAll()
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, map[string]any{
			"id":        item.ID,
			"state":     item.State,
			"height":    item.Height,
			"target":    item.Target,
			"mode":      item.Mode,
			"updated_at": item.UpdatedAt,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"bridges": out})
}

func (a *Application) handleCalibrate(w http.ResponseWriter, r *http.Request) {
	var req calibrateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	a.match.Calibrate(req.Aircraft, req.Offset)
	writeJSON(w, http.StatusOK, map[string]any{
		"aircraft": req.Aircraft,
		"offset":   a.match.Calibration().Offset(req.Aircraft),
	})
}

func (a *Application) handleTransition(w http.ResponseWriter, r *http.Request) {
	var req transitionRequest
	if !decodeBody(w, r, &req) {
		return
	}
	ok := model.BridgeTransition(req.From, req.To)
	writeJSON(w, http.StatusOK, map[string]any{"bridge": req.Bridge, "allowed": ok})
}

func (a *Application) handleMatchProfile(w http.ResponseWriter, r *http.Request) {
	types := a.match.AircraftTypes()
	out := make([]map[string]any, 0, len(types))
	for _, aircraft := range types {
		profile, _ := match.Profile(aircraft)
		out = append(out, map[string]any{
			"aircraft": aircraft,
			"min":      profile.MinHeight,
			"max":      profile.MaxHeight,
			"category": profile.Category,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"profiles": out})
}
