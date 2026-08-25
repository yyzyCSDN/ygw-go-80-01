package main

import (
	"encoding/json"
	"net/http"

	"bridgecontrol/internal/model"
)

type conflictRequest struct {
	BridgeA model.BridgeID `json:"bridge_a"`
	BridgeB model.BridgeID `json:"bridge_b"`
}

func (a *Application) handleStatus(w http.ResponseWriter, r *http.Request) {
	summary := a.alarm.Status().Summary()
	commands, _ := a.record.ReadAll()
	recordStats := a.record.Stats()
	diskUsage, _ := a.record.DiskUsage()
	fleet := a.bridges.FleetSummary()
	events := a.alarm.Status().List()
	eventItems := make([]map[string]any, 0, len(events))
	for _, event := range events {
		eventItems = append(eventItems, map[string]any{
			"bridge": event.Bridge,
			"kind":   event.Kind,
			"level":  event.Level,
			"detail": event.Detail,
		})
	}
	windSamples := a.wind.Samples()
	lastGust := 0.0
	if len(windSamples) > 0 {
		lastGust = windSamples[len(windSamples)-1].Speed
	}
	failures := map[string]any{}
	retries := map[string]any{}
	for _, id := range a.bridges.All() {
		failures[string(id.ID)] = a.alarm.Failures(id.ID)
		retries[string(id.ID)] = a.alarm.DockRetries(id.ID)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"alarm_summary":    summary,
		"critical_bridges": a.alarm.Status().CriticalBridges(),
		"wind": map[string]any{
			"speed":     a.wind.Speed(),
			"threshold": a.wind.Threshold(),
			"max_gust":  a.wind.MaxGust(),
			"last_gust": lastGust,
			"samples":   a.wind.SampleCount(),
		},
		"command_count": len(commands),
		"pending":       len(a.panel.AllCommands()),
		"record": map[string]any{
			"rotations":   recordStats.Rotations,
			"open_files":  a.record.OpenHandles(),
			"rotations2":  a.record.RotationCount(),
			"active_path": a.record.ActivePath(),
			"disk_bytes":  diskUsage,
		},
		"events":   eventItems,
		"failures": failures,
		"dock_retries": retries,
		"fleet": map[string]any{
			"total":   fleet.Total,
			"docked":  fleet.Docked,
			"parked":  fleet.Parked,
			"aligned": fleet.Aligned,
			"moving":  fleet.Moving,
			"remote":  fleet.Remote,
		},
	})
}

func (a *Application) handlePrepare(w http.ResponseWriter, r *http.Request) {
	id := model.BridgeID(r.PathValue("id"))
	if err := a.bridges.Prepare(r.Context(), id); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bridge": id, "state": "aligned"})
}

func (a *Application) handleCommands(w http.ResponseWriter, r *http.Request) {
	commands, err := a.record.ReadAll()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	items := make([]map[string]any, 0, len(commands))
	for _, cmd := range commands {
		items = append(items, map[string]any{
			"id":     cmd.ID,
			"bridge": cmd.Bridge,
			"kind":   cmd.Kind,
			"detail": cmd.Detail,
			"at":     cmd.CreatedAt,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"commands": items})
}

func (a *Application) handleConflict(w http.ResponseWriter, r *http.Request) {
	var req conflictRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := a.interlock.CheckConflict(req.BridgeA, req.BridgeB); err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"conflicting": true, "conflicts": a.interlock.ConflictTable().Count()})
		return
	}
	a.interlock.ConflictTable().Add(req.BridgeA, req.BridgeB)
	writeJSON(w, http.StatusOK, map[string]any{"conflicting": false, "conflicts": a.interlock.ConflictTable().Count()})
}

func (a *Application) handleQueue(w http.ResponseWriter, r *http.Request) {
	var req bridgeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	seq := a.panel.Queue(req.Bridge, model.CommandDock, "queued")
	writeJSON(w, http.StatusOK, map[string]any{"bridge": req.Bridge, "seq": seq})
}
