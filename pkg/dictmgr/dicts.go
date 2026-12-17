package dictmgr

import (
	"log/slog"
	"os"
	"path/filepath"

	"github.com/ilius/ayandict/v3/pkg/dictmgr/internal/dicts"
)

const DictResPathBase = "/dict-res/"

func DictSymbol(dictKey string) string {
	ds := dicts.DictSettingsMap[dictKey]
	if ds == nil {
		return ""
	}
	return ds.Symbol
}

func DictShowTerms(dictKey string) bool {
	ds := dicts.DictSettingsMap[dictKey]
	if ds == nil {
		return true
	}
	return !ds.HideTermsHeader
}

func CloseDicts() {
	for _, dic := range dicts.DictList {
		if dic.Disabled() {
			continue
		}
		dic.Close()
	}
}

func DictResFile(dictKey string, resPath string) (string, bool) {
	dic := dicts.DictByKey[dictKey]
	if dic == nil {
		dic = dicts.DictByName[dictKey]
	}
	if dic == nil {
		return "", false
	}
	resDir := dic.ResourceDir()
	if resDir == "" {
		return "", false
	}
	fpath := filepath.Join(resDir, resPath)
	_, err := os.Stat(fpath)
	if err != nil {
		if err != os.ErrNotExist {
			slog.Error("error", "err", err)
		}
		return "", false
	}
	return fpath, true
}

func AudioVolume(dictKey string) int {
	ds := dicts.DictSettingsMap[dictKey]
	if ds == nil {
		slog.Error("AudioVolume: no Settings value", "dictKey", dictKey)
		return 100
	}
	if ds.AudioVolume == 0 {
		return 100
	}
	return ds.AudioVolume
}

func AudioAutoPlay(dictKey string) bool {
	ds := dicts.DictSettingsMap[dictKey]
	if ds == nil {
		slog.Error("AudioAutoPlay: no Settings value", "dictKey", dictKey)
		return false
	}
	return !ds.AudioAutoPlayDisable
}
