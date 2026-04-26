package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/df-mc/dragonfly/server"
	"github.com/df-mc/dragonfly/server/player/chat"
	"github.com/pelletier/go-toml"
	"github.com/redstonecraftgg/df-detoxify/listener"
)

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)
	chat.Global.Subscribe(chat.StdoutSubscriber{})
	conf, threshold, err := readConfig(slog.Default())
	if err != nil {
		panic(err)
	}

	srv := conf.New()
	srv.CloseOnProgramEnd()

	srv.Listen()
	for p := range srv.Accept() {
		_ = p
		p.Handle(listener.ListenerHandler{Threshold: threshold})
	}
}

func readConfig(log *slog.Logger) (server.Config, listener.ThresholdConfig, error) {
	c := server.DefaultConfig()
	var zero server.Config
	threshold := listener.DefaultThresholdConfig()
	if _, err := os.Stat("config.toml"); os.IsNotExist(err) {
		data, err := toml.Marshal(c)
		if err != nil {
			return zero, threshold, fmt.Errorf("encode default config: %v", err)
		}
		if err := os.WriteFile("config.toml", data, 0644); err != nil {
			return zero, threshold, fmt.Errorf("create default config: %v", err)
		}
		conf, err := c.Config(log)
		return conf, threshold, err
	}
	data, err := os.ReadFile("config.toml")
	if err != nil {
		return zero, threshold, fmt.Errorf("read config: %v", err)
	}
	if err := toml.Unmarshal(data, &c); err != nil {
		return zero, threshold, fmt.Errorf("decode config: %v", err)
	}

	type rawConfig struct {
		Detoxify listener.ThresholdConfig `toml:"Detoxify"`
	}
	var raw rawConfig
	if err := toml.Unmarshal(data, &raw); err != nil {
		return zero, threshold, fmt.Errorf("decode detoxify config: %v", err)
	}
	raw.Detoxify.ApplyDefaults()

	conf, err := c.Config(log)
	if err != nil {
		return zero, threshold, err
	}
	return conf, raw.Detoxify, nil
}
