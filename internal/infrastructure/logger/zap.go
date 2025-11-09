package logger

import (
	"github.com/mark47B/reddit-clone/internal/configs"
	"go.uber.org/zap"
)

func NewZapLogger(cfg configs.LogConfig) *zap.SugaredLogger {
	config := zap.NewProductionConfig()
	if len(cfg.OutputsStd) > 0 {
		config.OutputPaths = cfg.OutputsStd

	}
	if len(cfg.OutputsErr) > 0 {
		config.ErrorOutputPaths = cfg.OutputsErr
	}
	config.Level = zap.NewAtomicLevelAt(cfg.Level)

	logger, err := config.Build()
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	sugar := logger.Sugar()

	sugar.Infow("[zap] Reddit clone started",
		"version", "1.0.0",
		"env", "debug",
	)

	return sugar
}
