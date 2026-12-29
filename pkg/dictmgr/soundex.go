package dictmgr

import (
	"log/slog"
	"sync"

	common "codeberg.org/ilius/go-dict-commons"
	"codeberg.org/ilius/go-dict-commons/search_utils"
	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/dictmgr/internal/dicts"
	"github.com/ilius/ayandict/v3/pkg/mysoundex"
)

var (
	soundexMu       sync.RWMutex
	soundexSearcher *mysoundex.SoundexSearcher
)

func SetSoundexSearcher(ss *mysoundex.SoundexSearcher) {
	if dicts.ConcurrentAccess() {
		soundexMu.Lock()
		defer soundexMu.Unlock()
	}
	soundexSearcher = ss
}

func getSoundexSearcher() *mysoundex.SoundexSearcher {
	if !dicts.ConcurrentAccess() {
		return soundexSearcher
	}
	soundexMu.RLock()
	defer soundexMu.RUnlock()
	return soundexSearcher
}

func LookupSoundexHTML(
	query string,
	conf *config.Config,
	resultFlags uint32,
	limit int,
) []common.SearchResultIface {
	ss := getSoundexSearcher()
	if ss == nil {
		slog.Error("soundex is not enabled")
		return nil
	}
	var results []common.SearchResultIface
	dicts.Read(func() {
		results = []common.SearchResultIface{}
		workerCount := conf.SearchWorkerCount
		timeout := conf.SearchTimeout
		args := &search_utils.ScoreFuzzyArgs{
			Query:          query,
			QueryRunes:     []rune(query),
			QueryWordCount: 1,
		}
		for _, word := range ss.Lookup(query) {
			for _, dic := range dicts.DictList {
				if dic.Disabled() || !dic.Loaded() {
					continue
				}
				tmpResults := dic.SearchExact(
					word, // query
					workerCount,
					timeout,
				)
				for _, resLow := range tmpResults {
					if len(resLow.F_Terms) == 0 {
						slog.Warn("bad result with no terms", "resLow", resLow)
						continue
					}
					delta := len(query) - len(resLow.F_Terms[0])
					delta = max(delta, -delta)
					delta = min(10, delta)
					score := search_utils.ScoreFuzzy(
						resLow.F_Terms,
						args,
						nil, // buff
					)
					if score == 0 {
						score = score + 10 - uint8(delta)
					}
					resLow.F_Score = score
					results = append(results, NewSearchResult(resLow, dic, conf, resultFlags))
				}
			}
		}
		slog.Info("LookupSoundexHTML: got results", "query", query, "count", len(results))
		sortResults(results, dicts.DictsOrder)
		if limit == 0 {
			limit = conf.MaxResultsTotal
		}
		if len(results) > limit {
			results = results[:limit]
		}
		materializeResults(results)
	})
	return results
}
