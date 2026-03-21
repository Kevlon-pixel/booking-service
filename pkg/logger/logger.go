package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func NewFromGinMode(mode string) *zap.Logger {
	if mode == "release" {
		cfg := zap.NewProductionConfig()
		return mustBuild(cfg)
	}

	cfg := zap.NewDevelopmentConfig()
	cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	return mustBuild(cfg)
}

func mustBuild(cfg zap.Config) *zap.Logger {
	l, err := cfg.Build()
	if err != nil {
		panic(err)
	}

	return l
}
