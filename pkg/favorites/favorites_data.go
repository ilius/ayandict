package favorites

import (
	"encoding/json"
	"log/slog"
	"math/rand"
	"os"
	"sync"
)

type Favorites struct {
	List []string
	Map  map[string]int
	mu   sync.RWMutex
}

func (fav *Favorites) buildMapLocked() {
	m := map[string]int{}
	for i, s := range fav.List {
		m[s] = i
	}
	fav.Map = m
}

func (fav *Favorites) BuildMap() {
	fav.mu.Lock()
	defer fav.mu.Unlock()
	fav.buildMapLocked()
}

func (fav *Favorites) Has(item string) bool {
	fav.mu.RLock()
	defer fav.mu.RUnlock()
	_, ok := fav.Map[item]
	return ok
}

func (fav *Favorites) Add(item string) {
	fav.mu.Lock()
	defer fav.mu.Unlock()
	fav.Map[item] = len(fav.List)
	fav.List = append(fav.List, item)
}

func (fav *Favorites) Remove(item string) int {
	fav.mu.Lock()
	defer fav.mu.Unlock()
	index, ok := fav.Map[item]
	if !ok {
		return -1
	}
	fav.List = append(fav.List[:index], fav.List[index+1:]...)
	fav.buildMapLocked()
	return index
}

func (fav *Favorites) Load(fpath string) error {
	jsonBytes, err := os.ReadFile(fpath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var list []string
	err = json.Unmarshal(jsonBytes, &list)
	if err != nil {
		return err
	}
	fav.mu.Lock()
	fav.List = list
	fav.buildMapLocked()
	fav.mu.Unlock()
	return nil
}

func (fav *Favorites) Save(fpath string) error {
	fav.mu.RLock()
	list := append([]string(nil), fav.List...)
	fav.mu.RUnlock()

	jsonBytes, err := json.Marshal(list)
	if err != nil {
		return err
	}
	slog.Info("Saving favorites", "fpath", fpath)
	err = os.WriteFile(fpath, jsonBytes, 0o644)
	if err != nil {
		return err
	}
	return nil
}

func (fav *Favorites) Random() string {
	fav.mu.RLock()
	defer fav.mu.RUnlock()
	if len(fav.List) == 0 {
		return ""
	}
	index := rand.Intn(len(fav.List))
	return fav.List[index]
}

func (fav *Favorites) GetIndex(item string) (int, bool) {
	fav.mu.RLock()
	defer fav.mu.RUnlock()
	idx, ok := fav.Map[item]
	return idx, ok
}

func (fav *Favorites) Len() int {
	fav.mu.RLock()
	defer fav.mu.RUnlock()
	return len(fav.List)
}

func (fav *Favorites) Items() []string {
	fav.mu.RLock()
	defer fav.mu.RUnlock()
	return append([]string(nil), fav.List...)
}
