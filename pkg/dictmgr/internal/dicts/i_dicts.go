package dicts

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"time"

	common "codeberg.org/ilius/go-dict-commons"
	"codeberg.org/ilius/go-stardict/v2"
	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/logging"
)

const dictsJsonFilename = "dicts.json"

var (
	DictList        []common.Dictionary
	DictByName      = map[string]common.Dictionary{}
	DictsOrder      map[string]int
	DictSettingsMap = map[string]*DictionarySettings{}
)

// var sqldictOpen = func([]string, map[string]int) []common.Dictionary {
// 	return nil
// }

func init() {
	stardict.ErrorHandler = func(err error) {
		logging.ShowErrorDialog(err.Error())
	}
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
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
	return absInt(s.Order[s.List[i].DictName()]) < absInt(s.Order[s.List[j].DictName()])
}

func Reorder(order map[string]int) {
	sort.Sort(DictionaryListSorter{
		List:  DictList,
		Order: order,
	})
}

func loadDictsSettings() (
	map[string]*DictionarySettings,
	map[string]int,
	error,
) {
	order := map[string]int{}
	settingsMap := map[string]*DictionarySettings{}
	fpath := filepath.Join(config.GetConfigDir(), dictsJsonFilename)
	jsonBytes, err := os.ReadFile(fpath)
	if err != nil {
		if os.IsNotExist(err) {
			return settingsMap, order, nil
		}
		return settingsMap, order, err
	}
	err = json.Unmarshal(jsonBytes, &settingsMap)
	if err != nil {
		return settingsMap, order, err
	}
	for dictName, ds := range settingsMap {
		order[dictName] = ds.Order
		if ds.Symbol == "" {
			ds.Symbol = common.DefaultSymbol(dictName)
		}
	}
	return settingsMap, order, nil
}

func SaveDictsSettings(settingsMap map[string]*DictionarySettings) error {
	jsonBytes, err := json.MarshalIndent(settingsMap, "", "\t")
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

func getDictNameByHashMap() map[string][]string {
	byHash := map[string][]string{}
	for dictName, ds := range DictSettingsMap {
		if ds.Hash == "" {
			continue
		}
		byHash[ds.Hash] = append(byHash[ds.Hash], dictName)
	}
	return byHash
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
	var err error
	DictSettingsMap, DictsOrder, err = loadDictsSettings()
	if err != nil {
		slog.Error("error reading dicts.json: " + err.Error())
	}
	createDirectories(conf)

	t := time.Now()
	DictList, err = stardict.Open(conf.DirectoryList, DictsOrder)
	if err != nil {
		panic(err)
	}

	// to support another format, you can call pkg.Open just like stardict
	// and append them new dicList to this dicList. since we are sorting them
	// here in Reorder after loading all dictionaries

	DictByName = map[string]common.Dictionary{}
	for _, dic := range DictList {
		DictByName[dic.DictName()] = dic
	}

	slog.Info("Loaded dictionaries", "dt", time.Since(t))

	nameByHash := getDictNameByHashMap()

	newDictSettings := func(dic common.Dictionary, index int) *DictionarySettings {
		hash := Hash(dic)
		if hash != "" {
			prevNames := nameByHash[hash]
			if len(prevNames) > 0 {
				slog.Info("init: found renamed dicts:", "prevNames", prevNames)
				prevName := prevNames[0]
				ds := DictSettingsMap[prevName]
				delete(DictSettingsMap, prevName)
				delete(DictsOrder, prevName)
				return ds
			}
		}
		return &DictionarySettings{
			Symbol: common.DefaultSymbol(dic.DictName()),
			Order:  index,
			Hash:   hash,
		}
	}

	modified := false
	for index, dic := range DictList {
		dictName := dic.DictName()
		ds := DictSettingsMap[dictName]
		if ds == nil {
			slog.Info("init: found new dict", "dictName", dictName)
			ds = newDictSettings(dic, index)
			DictSettingsMap[dictName] = ds
			DictsOrder[dictName] = ds.Order
			modified = true
			continue
		}
		if ds.Hash == "" {
			hash := Hash(dic)
			if hash != "" {
				ds.Hash = hash
				modified = true
			}
		}
	}
	if modified {
		err := SaveDictsSettings(DictSettingsMap)
		if err != nil {
			slog.Error("error saving dicts settings: " + err.Error())
		}
	}

	Reorder(DictsOrder)
}
