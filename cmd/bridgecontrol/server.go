package main

import (
	"context"
	"errors"
	"net/http"
	"time"

	"bridgecontrol/internal/alarm"
	"bridgecontrol/internal/bridge"
	"bridgecontrol/internal/interlock"
	"bridgecontrol/internal/match"
	"bridgecontrol/internal/panel"
	"bridgecontrol/internal/record"
	"bridgecontrol/internal/wind"
)

type Application struct {
	cfg       Config
	httpSrv   *http.Server
	bridges   *bridge.Service
	match     *match.Service
	interlock *interlock.Service
	alarm     *alarm.Service
	panel     *panel.Service
	record    *record.Service
	wind      *wind.Service
}

func BuildApplication(cfg Config) (*Application, error) {
	rec, err := record.NewService(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	windSvc := wind.NewService(cfg.WindThreshold)
	br := bridge.NewService(bridge.Options{LiftTimeout: cfg.LiftTimeout})
	mch := match.NewService(br)
	alm := alarm.NewService(br, rec)
	ic := interlock.NewService(interlock.Options{Bridges: br, Wind: windSvc, Alarm: alm})
	pnl := panel.NewService(br)

	br.SetHeights(mch)
	br.SetPlans(mch)
	br.SetSafety(ic)
	br.SetAlarm(alm)

	for _, yard := range defaultYard() {
		br.Register(yard.ID, yard.Aircraft)
	}
	br.CaptureBootstrap()

	app := &Application{
		cfg:       cfg,
		bridges:   br,
		match:     mch,
		interlock: ic,
		alarm:     alm,
		panel:     pnl,
		record:    rec,
		wind:      windSvc,
	}
	app.registerRoutes()
	return app, nil
}

func (a *Application) registerRoutes() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", a.handleConsole)
	mux.HandleFunc("GET /healthz", a.handleHealth)
	mux.HandleFunc("POST /api/v1/match", a.handleMatch)
	mux.HandleFunc("POST /api/v1/match/adjust", a.handleAdjust)
	mux.HandleFunc("POST /api/v1/bridges/{id}/dock", a.handleDock)
	mux.HandleFunc("POST /api/v1/bridges/{id}/undock", a.handleUndock)
	mux.HandleFunc("POST /api/v1/bridges/{id}/lift", a.handleLift)
	mux.HandleFunc("POST /api/v1/bridges/{id}/retract", a.handleRetract)
	mux.HandleFunc("POST /api/v1/bridges/{id}/prepare", a.handlePrepare)
	mux.HandleFunc("POST /api/v1/bridges/{id}/move", a.handleMove)
	mux.HandleFunc("POST /api/v1/panel/takeover", a.handleTakeover)
	mux.HandleFunc("POST /api/v1/panel/release", a.handleRelease)
	mux.HandleFunc("POST /api/v1/panel/queue", a.handleQueue)
	mux.HandleFunc("POST /api/v1/panel/drain", a.handleDrain)
	mux.HandleFunc("GET /api/v1/panel/pending", a.handlePending)
	mux.HandleFunc("POST /api/v1/wind", a.handleWind)
	mux.HandleFunc("GET /api/v1/bridges", a.handleListBridges)
	mux.HandleFunc("GET /api/v1/interlocks", a.handleListInterlocks)
	mux.HandleFunc("POST /api/v1/interlocks/conflict", a.handleConflict)
	mux.HandleFunc("GET /api/v1/status", a.handleStatus)
	mux.HandleFunc("GET /api/v1/commands", a.handleCommands)
	mux.HandleFunc("POST /api/v1/commands", a.handleWriteCommand)
	mux.HandleFunc("GET /api/v1/telemetry", a.handleTelemetry)
	mux.HandleFunc("GET /api/v1/profiles", a.handleMatchProfile)
	mux.HandleFunc("POST /api/v1/calibrate", a.handleCalibrate)
	mux.HandleFunc("POST /api/v1/transitions", a.handleTransition)
	mux.HandleFunc("POST /api/v1/simulate/writeback", a.handleSimulateWriteback)
	mux.HandleFunc("POST /api/v1/recovery", a.handleRecovery)
	a.httpSrv = &http.Server{
		Addr:              a.cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
}

func (a *Application) Serve() error {
	if a.httpSrv == nil {
		a.registerRoutes()
	}
	err := a.httpSrv.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (a *Application) Shutdown(ctx context.Context) error {
	if a.httpSrv == nil {
		return nil
	}
	return a.httpSrv.Shutdown(ctx)
}

func (a *Application) RunBackground(ctx context.Context) {
	rotate := time.NewTicker(6 * time.Hour)
	defer rotate.Stop()
	for {
		select {
		case <-ctx.Done():
			_ = a.record.Close()
			return
		case <-rotate.C:
			_ = a.record.Rotate()
		}
	}
}
