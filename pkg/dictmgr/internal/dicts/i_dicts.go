package dicts

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	common "codeberg.org/ilius/go-dict-commons"
	"codeberg.org/ilius/go-stardict/v2"
	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/logging"
)

const dictsJsonFilename = "dicts.json"

var (
	stateMu         sync.RWMutex
	singleThreaded  atomic.Bool
	DictList        []common.Dictionary
	DictByName      = map[string]common.Dictionary{}
	DictByKey       = map[string]common.Dictionary{}
	DictsOrder      map[string]int
	DictSettingsMap = map[string]*DictionarySettings{}
)

func SetConcurrentAccess(enabled bool) {
	singleThreaded.Store(!enabled)
}

func ConcurrentAccess() bool {
	return !singleThreaded.Load()
}

func Read(fn func()) {
	if singleThreaded.Load() {
		fn()
		return
	}
	stateMu.RLock()
	defer stateMu.RUnlock()
	fn()
}

func Write(fn func()) {
	if singleThreaded.Load() {
		fn()
		return
	}
	stateMu.Lock()
	defer stateMu.Unlock()
	fn()
}

func ReorderLocked(order map[string]int) {
	sort.Sort(DictionaryListSorter{
		List:  DictList,
		Order: order,
	})
}

func SnapshotDictList() []common.Dictionary {
	var list []common.Dictionary
	Read(func() {
		list = make([]common.Dictionary, len(DictList))
		copy(list, DictList)
	})
	return list
}

func LookupDict(key string) common.Dictionary {
	var dic common.Dictionary
	Read(func() {
		dic = DictByKey[key]
		if dic == nil {
			dic = DictByName[key]
		}
	})
	return dic
}

func GetSetting(key string) *DictionarySettings {
	var ds *DictionarySettings
	Read(func() {
		if v := DictSettingsMap[key]; v != nil {
			ds = v.Clone()
		}
	})
	return ds
}

func DictKey(dic common.Dictionary) string {
	if path := dic.InfoPath(); path != "" {
		return filepath.Clean(path)
	}
	return dic.DictName()
}

// var sqldictOpen = func([]string, map[string]int) []common.Dictionary {
// 	return nil
// }

func init() {
	stardict.ErrorHandler = func(err error) {
		logging.ShowErrorDialog(err.Error())
	}
}

func absInt(x int) int {
	return max(x, -x)
}

type DictionaryListSorter struct {
	Order map[string]int
	List  []common.Dictionary
}

func (s DictionaryListSorter) Len() int {
	return len(s.List)
}

func (s DictionaryListSorter) Swap(i, j int) {
	s.List[i], s.List[j] = s.List[j], s.List[i]
}

func (s DictionaryListSorter) Less(i, j int) bool {
	return absInt(s.Order[DictKey(s.List[i])]) < absInt(s.Order[DictKey(s.List[j])])
}

func Reorder(order map[string]int) {
	Write(func() {
		ReorderLocked(order)
	})
}

func loadDictsSettings() (map[string]*DictionarySettings, error) {
	settingsMap := map[string]*DictionarySettings{}
	fpath := filepath.Join(config.GetConfigDir(), dictsJsonFilename)
	jsonBytes, err := os.ReadFile(fpath)
	if err != nil {
		if os.IsNotExist(err) {
			return settingsMap, nil
		}
		return settingsMap, err
	}
	err = json.Unmarshal(jsonBytes, &settingsMap)
	if err != nil {
		return settingsMap, err
	}
	for key, ds := range settingsMap {
		if ds.Symbol == "" && !filepath.IsAbs(key) {
			ds.Symbol = common.DefaultSymbol(key)
		}
	}
	return settingsMap, nil
}

func SaveDictsSettings(settingsMap map[string]*DictionarySettings) error {
	jsonBytes, err := json.MarshalIndent(
		settingsMap,
		"",   // prefix
		"\t", // indent
	)
	if err != nil {
		return err
	}
	fpath := filepath.Join(config.GetConfigDir(), dictsJsonFilename)
	err = os.WriteFile(fpath, jsonBytes, 0o644)
	if err != nil {
		return err
	}
	return nil
}

func dictNameFromSettingsKey(key string) string {
	if filepath.IsAbs(key) {
		info, err := stardict.ReadInfo(key)
		if err == nil {
			return info.DictName()
		}
	}
	return key
}

func findSettingsKeyByHash(
	settingsMap map[string]*DictionarySettings,
	hash string,
	currentKeys map[string]bool,
) string {
	if hash == "" {
		return ""
	}
	candidates := []string{}
	for key, ds := range settingsMap {
		if currentKeys[key] {
			continue
		}
		if ds.Hash == hash {
			candidates = append(candidates, key)
		}
	}
	if len(candidates) == 0 {
		return ""
	}
	sort.Strings(candidates)
	return candidates[0]
}

func createDirectories(conf *config.Config) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}
	for _, dirPath := range conf.DirectoryList {
		if !filepath.IsAbs(dirPath) {
			dirPath = filepath.Join(homeDir, dirPath)
		}
		_, err := os.Stat(dirPath)
		if err != nil && os.IsNotExist(err) {
			slog.Info("Creating directory", "path", dirPath)
			err = os.MkdirAll(dirPath, 0o755)
			if err != nil {
				slog.Error("error creating directiry", "err", err, "path", dirPath)
			}
		}
	}
}

func InitDicts(conf *config.Config) {
	rawSettings, err := loadDictsSettings()
	if err != nil {
		slog.Error("error reading dicts.json: " + err.Error())
	}
	createDirectories(conf)

	// stardict.Open keys order by DictName, so we can only decide whether to
	// skip loading a given name when all dictionaries with that name are disabled.
	nameAnyEnabled := map[string]bool{}
	seenNames := map[string]bool{}
	for key, ds := range rawSettings {
		name := dictNameFromSettingsKey(key)
		seenNames[name] = true
		if ds.Order >= 0 {
			nameAnyEnabled[name] = true
		}
	}
	orderByDictName := map[string]int{}
	for name := range seenNames {
		if !nameAnyEnabled[name] {
			orderByDictName[name] = -1
		}
	}

	t := time.Now()
	dictList, err := stardict.Open(conf.DirectoryList, orderByDictName)
	if err != nil {
		panic(err)
	}

	// to support another format, you can call pkg.Open just like stardict
	// and append them new dicList to this dicList. since we are sorting them
	// here in Reorder after loading all dictionaries

	slog.Info("Loaded dictionaries", "dt", time.Since(t))

	currentKeys := make(map[string]bool, len(dictList))
	currentNames := make(map[string]bool, len(dictList))
	for _, dic := range dictList {
		currentKeys[DictKey(dic)] = true
		currentNames[dic.DictName()] = true
	}

	settingsMap := make(map[string]*DictionarySettings, len(dictList))
	orderMap := make(map[string]int, len(dictList))
	modified := false

	for index, dic := range dictList {
		key := DictKey(dic)
		dictName := dic.DictName()

		var ds *DictionarySettings
		consumedKey := key

		if v, ok := rawSettings[key]; ok {
			ds = v
			delete(rawSettings, key)
		}
		if ds == nil && dictName != key {
			if v, ok := rawSettings[dictName]; ok {
				ds = v
				consumedKey = dictName
				delete(rawSettings, dictName)
			}
		}
		hash := ""
		if ds == nil {
			hash = Hash(dic)
			oldKey := findSettingsKeyByHash(
				rawSettings, // settingsMap
				hash,
				currentKeys,
			)
			if oldKey != "" {
				slog.Info("init: found renamed dict", "dictName", dictName, "prevKey", oldKey)
				ds = rawSettings[oldKey]
				consumedKey = oldKey
				delete(rawSettings, oldKey)
			}
		}
		if ds == nil {
			slog.Info("init: found new dict", "dictName", dictName)
			ds = &DictionarySettings{
				Symbol: common.DefaultSymbol(dictName),
				Order:  index,
				Hash:   hash,
			}
		} else if ds.Hash == "" {
			if hash == "" {
				hash = Hash(dic)
			}
			if hash != "" {
				ds.Hash = hash
				modified = true
			}
		}
		if consumedKey != key {
			modified = true
		}
		if ds.Symbol == "" {
			ds.Symbol = common.DefaultSymbol(dictName)
			modified = true
		}
		settingsMap[key] = ds
		orderMap[key] = ds.Order
	}

	// Drop stale old-format entries (keyed by book name) for dictionaries that
	// still exist, since their path-keyed entry has already been created.
	for key := range rawSettings {
		if !filepath.IsAbs(key) && currentNames[key] {
			delete(rawSettings, key)
			modified = true
		}
	}
	// Keep settings for dictionaries that are currently missing.
	for key, ds := range rawSettings {
		settingsMap[key] = ds
		orderMap[key] = ds.Order
	}

	dictByKey := make(map[string]common.Dictionary, len(dictList))
	dictByName := make(map[string]common.Dictionary, len(dictList))
	for _, dic := range dictList {
		key := DictKey(dic)
		dictByKey[key] = dic
		name := dic.DictName()
		if _, ok := dictByName[name]; !ok {
			dictByName[name] = dic
		}
		ds := settingsMap[key]
		if ds != nil {
			dic.SetDisabled(ds.Order < 0)
		} else {
			dic.SetDisabled(false)
		}
		if dic.Disabled() && dic.Loaded() {
			dic.Close()
		}
	}

	if modified {
		err := SaveDictsSettings(settingsMap)
		if err != nil {
			slog.Error("error saving dicts settings: " + err.Error())
		}
	}

	sort.Sort(DictionaryListSorter{
		List:  dictList,
		Order: orderMap,
	})

	Write(func() {
		DictList = dictList
		DictsOrder = orderMap
		DictSettingsMap = settingsMap
		DictByKey = dictByKey
		DictByName = dictByName
	})
}
