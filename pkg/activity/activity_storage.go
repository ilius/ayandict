package activity

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/ilius/ayandict/v3/pkg/config"
)

func NewActivityStorage(conf *config.Config, configDir string) *ActivityStorage {
	return &ActivityStorage{
		frequencyFilePath: filepath.Join(configDir, "frequent.json"),
		historyFilePath:   filepath.Join(configDir, "history.json"),
		frequencyMap:      map[string]int{},
		saveMutex:         &sync.Mutex{},
		historyMutex:      &sync.Mutex{},
		historyMaxSize:    conf.HistoryMaxSize,
	}
}

type ActivityStorage struct {
	frequencyFilePath string
	historyFilePath   string

	frequencyMap map[string]int
	freqMutex    sync.RWMutex

	saveMutex *sync.Mutex

	history        []string
	historyMutex   *sync.Mutex
	historyMaxSize int
}

type FrequencyItem struct {
	Word  string
	Count int
}

func (s *ActivityStorage) AddFrequency(word string, plus int) {
	s.freqMutex.Lock()
	s.frequencyMap[word] += plus
	s.freqMutex.Unlock()
}

func (s *ActivityStorage) ClearFrequency() {
	s.freqMutex.Lock()
	s.frequencyMap = map[string]int{}
	s.freqMutex.Unlock()
}

func (s *ActivityStorage) LoadFrequency() ([]FrequencyItem, error) {
	pathStr := s.frequencyFilePath
	jsonBytes, err := os.ReadFile(pathStr)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("error loading frequency: %w", err)
		}
		return nil, nil
	}
	countMap := map[string]int{}
	err = json.Unmarshal(jsonBytes, &countMap)
	if err != nil {
		return nil, fmt.Errorf("bad frequency file %#v: %w", pathStr, err)
	}
	s.freqMutex.Lock()
	s.frequencyMap = countMap
	countList := make([]FrequencyItem, 0, len(countMap))
	for key, count := range countMap {
		countList = append(countList, FrequencyItem{Word: key, Count: count})
	}
	s.freqMutex.Unlock()

	sort.Slice(countList, func(i, j int) bool {
		return countList[i].Count > countList[j].Count
	})
	return countList, nil
}

func (s *ActivityStorage) SaveFrequency() error {
	s.freqMutex.RLock()
	mapCopy := make(map[string]int, len(s.frequencyMap))
	for key, count := range s.frequencyMap {
		mapCopy[key] = count
	}
	s.freqMutex.RUnlock()

	s.saveMutex.Lock()
	defer s.saveMutex.Unlock()
	jsonBytes, err := json.MarshalIndent(
		mapCopy,
		"",   // prefix
		"\t", // indent
	)
	if err != nil {
		return err
	}
	err = os.WriteFile(s.frequencyFilePath, jsonBytes, 0o644)
	if err != nil {
		return err
	}
	return nil
}

func (s *ActivityStorage) LoadHistory() ([]string, error) {
	pathStr := s.historyFilePath
	jsonBytes, err := os.ReadFile(pathStr)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("error loading history: %w", err)
		}
		return nil, nil
	}
	var loaded []string
	err = json.Unmarshal(jsonBytes, &loaded)
	if err != nil {
		return nil, fmt.Errorf("bad history file %#v: %w", pathStr, err)
	}
	s.historyMutex.Lock()
	s.history = loaded
	historyCopy := append([]string(nil), s.history...)
	s.historyMutex.Unlock()
	return historyCopy, nil
}

func (h *ActivityStorage) SaveHistory() error {
	h.historyMutex.Lock()
	historyCopy := append([]string(nil), h.history...)
	h.historyMutex.Unlock()

	h.saveMutex.Lock()
	defer h.saveMutex.Unlock()
	jsonBytes, err := json.MarshalIndent(
		historyCopy,
		"",   // prefix
		"\t", // indent
	)
	if err != nil {
		return err
	}
	return os.WriteFile(h.historyFilePath, jsonBytes, 0o644)
}

func (h *ActivityStorage) AddHistory(query string) bool {
	h.historyMutex.Lock()
	defer h.historyMutex.Unlock()
	if len(h.history) > 0 && query == h.history[len(h.history)-1] {
		return false
	}
	h.history = append(h.history, query)
	if len(h.history) > h.historyMaxSize {
		h.history = h.history[len(h.history)-h.historyMaxSize:]
	}
	return true
}

func (h *ActivityStorage) ClearHistory() {
	h.historyMutex.Lock()
	h.history = []string{}
	h.historyMutex.Unlock()
}
