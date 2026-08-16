package loadEnv

import (
	"log/slog"
	"os"
	"path/filepath"

	"github.com/buexplain/zckg/zcconfig"
)

func init() {
	wd, err := os.Getwd()
	if err != nil {
		slog.Default().Error("os.Getwd", "err", err)
		os.Exit(1)
	}
	if err = zcconfig.LoadEnv(filepath.Join(wd, ".env")); err != nil {
		slog.Default().Error("zcconfig.LoadEnv", "err", err)
		os.Exit(1)
	}
}
