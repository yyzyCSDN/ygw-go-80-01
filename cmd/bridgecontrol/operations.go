package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"bridgecontrol/internal/model"
)

type commandRequest struct {
	Bridge model.BridgeID  `json:"bridge"`
	Kind   model.CommandKind `json:"kind"`
	Detail string           `json:"detail"`
}

func (a *Application) handleWriteCommand(w http.ResponseWriter, r *http.Request) {
	var req commandRequest
	if !decodeBody(w, r, &req) {
		return
	}
	writer, err := a.record.Writer()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}
	line := fmt.Sprintf("%s|%s|%s|%s\n", req.Bridge, req.Kind, req.Detail, time.Now().UTC().Format(time.RFC3339Nano))
	_, _ = writer.WriteString(line)
	if err := a.record.Release(writer); err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"written": true})
}

func (a *Application) handleRetract(w http.ResponseWriter, r *http.Request) {
	id := model.BridgeID(r.PathValue("id"))
	ctx, cancel := context.WithTimeout(r.Context(), a.cfg.LiftTimeout)
	defer cancel()
	if err := a.bridges.Retract(ctx, id); err != nil {
		respondError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bridge": id, "state": "parked"})
}

func (a *Application) handleSimulateWriteback(w http.ResponseWriter, r *http.Request) {
	var req bridgeRequest
	if !decodeBody(w, r, &req) {
		return
	}
	a.bridges.SetWritebackHook(func(id model.BridgeID) error {
		if id == req.Bridge {
			return model.ErrRecordWrite
		}
		return nil
	})
	writeJSON(w, http.StatusOK, map[string]any{"bridge": req.Bridge, "simulated": true})
}

func (a *Application) handleDrain(w http.ResponseWriter, r *http.Request) {
	var req bridgeRequest
	if !decodeBody(w, r, &req) {
		return
	}
	commands := a.panel.Drain(req.Bridge)
	writeJSON(w, http.StatusOK, map[string]any{"bridge": req.Bridge, "drained": len(commands)})
}

func (a *Application) handlePending(w http.ResponseWriter, r *http.Request) {
	var req bridgeRequest
	if !decodeBody(w, r, &req) {
		return
	}
	commands := a.panel.Pending(req.Bridge)
	writeJSON(w, http.StatusOK, map[string]any{"bridge": req.Bridge, "pending": len(commands)})
}
