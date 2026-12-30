package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"runtime"

	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/doccompile"
)

func main() {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		slog.Error("failed to determine source directory")
		os.Exit(1)
	}
	srcRoot := filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", ".."))
	outDir := filepath.Join(config.Paths.CacheDir(), "doc")
	if err := doccompile.Compile(srcRoot, outDir); err != nil {
		slog.Error("failed to compile docs", "err", err)
		os.Exit(1)
	}
}
