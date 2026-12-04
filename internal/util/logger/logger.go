package logger

import (
	"context"
	"os"

	"go-template-shrl/config"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/lumberjack.v2"
)

type ctxKey string

const requestIDKey ctxKey = "request_id"

// Log is a no-op until Init, so packages and tests can log safely before startup finishes.
var Log = zap.NewNop()

func Init(cfg config.App) {
	// LOG_LEVEL: debug · info · warn · error (empty or unknown → info).
	level, err := zapcore.ParseLevel(cfg.LogLevel)
	if err != nil {
		level = zapcore.InfoLevel
	}

	encoderCfg := zap.NewProductionEncoderConfig()
	if cfg.LogTimeFormat != "" {
		encoderCfg.TimeKey = "timestamp"
		encoderCfg.EncodeTime = zapcore.TimeEncoderOfLayout(cfg.LogTimeFormat)
	}

	fileWriter := zapcore.AddSync(
		&lumberjack.Logger{
			Filename:   "logs/app.log",
			MaxSize:    cfg.LogMaxSize,
			MaxBackups: cfg.LogMaxBackups,
			MaxAge:     cfg.LogMaxAge,
			Compress:   true,
		})

	core := zapcore.NewTee(
		zapcore.NewCore(zapcore.NewJSONEncoder(encoderCfg), fileWriter, level),
		zapcore.NewCore(zapcore.NewJSONEncoder(encoderCfg), zapcore.AddSync(os.Stdout), level),
	)

	Log = zap.New(core, zap.AddCaller())
}

func SetRequestID(ctx context.Context, rid string) context.Context {
	return context.WithValue(ctx, requestIDKey, rid)
}

func GetRequestID(ctx context.Context) string {
	if rid, ok := ctx.Value(requestIDKey).(string); ok {
		return rid
	}
	return ""
}

func WithCtx(ctx context.Context) *zap.Logger {
	if rid := GetRequestID(ctx); rid != "" {
		return Log.With(zap.String("request_id", rid))
	}
	return Log
}

func Sync() {
	_ = Log.Sync()
}
