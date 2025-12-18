package logger

import (
	"go.uber.org/zap"
)

var Log *zap.Logger

func InitLogger() {
	l, _ := zap.NewProduction()
	Log = l
}
