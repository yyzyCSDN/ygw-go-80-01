package main

import (
	"flag"
	"time"
)

type Config struct {
	Addr          string
	DataDir       string
	LiftTimeout   time.Duration
	WindThreshold float64
}

func LoadConfig() Config {
	cfg := Config{}
	flag.StringVar(&cfg.Addr, "addr", "127.0.0.1:8090", "listen address")
	flag.StringVar(&cfg.DataDir, "dir", "./data", "data directory")
	flag.DurationVar(&cfg.LiftTimeout, "lift-timeout", 10*time.Second, "lift timeout")
	flag.Float64Var(&cfg.WindThreshold, "wind-threshold", 20, "wind threshold")
	flag.Parse()
	return cfg
}
