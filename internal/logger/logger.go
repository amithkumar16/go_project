package logger

import "go.uber.org/zap"

func InitLogger() *zap.Logger {
	log, _ := zap.NewProduction()
	return log
}
