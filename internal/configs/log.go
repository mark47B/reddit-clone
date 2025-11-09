package configs

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type LogConfig struct {
	OutputsStd []string
	OutputsErr []string
	Level      zapcore.Level
}

func LoadLogConfig() *LogConfig {
	cfg := LogConfig{
		OutputsStd: []string{"stdout"},
		OutputsErr: []string{"stderr"},
		Level:      zap.DebugLevel,
	}
	return &cfg
}
