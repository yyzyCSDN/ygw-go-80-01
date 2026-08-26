package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"

	"bridgecontrol/internal/model"
)

type matchRequest struct {
	Bridge   model.BridgeID   `json:"bridge"`
	Aircraft model.AircraftType `json:"aircraft"`
	Remeasure bool              `json:"remeasure"`
}

type liftRequest struct {
	Bridge model.BridgeID `json:"bridge"`
	Target model.DoorHeight `json:"target"`
}

type windRequest struct {
	Speed float64 `json:"speed"`
}

type bridgeRequest struct {
	Bridge model.BridgeID `json:"bridge"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (a *Application) handleConsole(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, filepath.Join(webRoot(), "console.html"))
}

func (a *Application) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *Application) handleMatch(w http.ResponseWriter, r *http.Request) {
	var req matchRequest
	if !decodeBody(w, r, &req) {
		return
	}
	var height model.DoorHeight
	var err error
	if req.Remeasure {
		height, err = a.match.Remeasure(req.Bridge, req.Aircraft)
	} else {
		height, err = a.match.Measure(req.Bridge, req.Aircraft)
	}
	if err != nil {
		respondError(w, http.StatusBadRequest, err)
		return
	}
	if err := a.bridges.SyncHeight(req.Bridge, req.Aircraft); err != nil {
		respondError(w, http.StatusBadRequest, err)
		return
	}
	if err := a.bridges.SyncPlan(req.Bridge); err != nil {
		respondError(w, http.StatusBadRequest, err)
		return
	}
	current, _ := a.match.BridgeHeight(req.Bridge)
	writeJSON(w, http.StatusOK, map[string]any{
		"bridge":  req.Bridge,
		"height":  height,
		"current": current,
		"state":   a.match.State(req.Bridge),
	})
}

func (a *Application) handleAdjust(w http.ResponseWriter, r *http.Request) {
	var req matchRequest
	if !decodeBody(w, r, &req) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), a.cfg.LiftTimeout)
	defer cancel()
	if err := a.match.Adjust(ctx, req.Bridge, req.Aircraft); err != nil {
		respondError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bridge": req.Bridge, "state": a.match.State(req.Bridge)})
}

func (a *Application) handleDock(w http.ResponseWriter, r *http.Request) {
	id := model.BridgeID(r.PathValue("id"))
	if err := a.bridges.Dock(r.Context(), id); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bridge": id, "state": "docked"})
}

func (a *Application) handleUndock(w http.ResponseWriter, r *http.Request) {
	id := model.BridgeID(r.PathValue("id"))
	if err := a.bridges.Undock(r.Context(), id); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bridge": id, "state": "retracting"})
}

func (a *Application) handleLift(w http.ResponseWriter, r *http.Request) {
	var req liftRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), a.cfg.LiftTimeout)
	defer cancel()
	if err := a.bridges.Lift(ctx, req.Bridge, req.Target); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bridge": req.Bridge, "height": req.Target})
}

func (a *Application) handleTakeover(w http.ResponseWriter, r *http.Request) {
	var req bridgeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := a.panel.Takeover(req.Bridge); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bridge": req.Bridge, "mode": "remote"})
}

func (a *Application) handleRelease(w http.ResponseWriter, r *http.Request) {
	var req bridgeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := a.panel.Release(req.Bridge); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bridge": req.Bridge, "mode": "local"})
}

func (a *Application) handleWind(w http.ResponseWriter, r *http.Request) {
	var req windRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	a.wind.Report(req.Speed)
	writeJSON(w, http.StatusOK, map[string]any{
		"speed":      req.Speed,
		"over_limit": a.wind.OverLimit(),
		"alert":      a.wind.AlertLevel(),
	})
}

func (a *Application) handleListBridges(w http.ResponseWriter, r *http.Request) {
	bridges := a.bridges.All()
	items := make([]map[string]any, 0, len(bridges))
	for _, b := range bridges {
		items = append(items, map[string]any{
			"id":      b.ID,
			"state":   b.State,
			"aircraft": b.Aircraft,
			"height":  b.Height,
			"remote":  b.Mode == model.ControlRemote,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"bridges": items})
}

func (a *Application) handleListInterlocks(w http.ResponseWriter, r *http.Request) {
	reports := a.interlock.ReportAll()
	items := make([]map[string]any, 0, len(reports))
	for _, report := range reports {
		items = append(items, map[string]any{
			"bridge":    report.Bridge,
			"state":     report.State,
			"conflicts": report.Conflicts,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"interlocks": items})
}

func (a *Application) handleRecovery(w http.ResponseWriter, r *http.Request) {
	if err := a.alarm.Recover(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"recovered": a.alarm.RecoveredCount()})
}

func webRoot() string {
	if root := os.Getenv("BRIDGECONTROL_WEB"); root != "" {
		return root
	}
	return "web"
}
