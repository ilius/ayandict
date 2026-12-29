package dictmgr

import (
	"log/slog"
	"math/rand"
	"sort"

	common "codeberg.org/ilius/go-dict-commons"
	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/dictmgr/internal/dicts"
)

func entryCount(dic common.Dictionary) int {
	if dic.Disabled() {
		return 0
	}
	n, err := dic.EntryCount()
	if err != nil {
		slog.Error("error", "err", err)
	}
	return n
}

func RandomEntry(conf *config.Config, resultFlags uint32) *SearchResult {
	var result *SearchResult
	dicts.Read(func() {
		dn := len(dicts.DictList)
		sums := make([]int, dn+1)
		for i, dic := range dicts.DictList {
			sums[i+1] = sums[i] + entryCount(dic)
		}
		totalEntryN := sums[dn]
		if totalEntryN == 0 {
			return
		}
		totalEntryI := rand.Intn(totalEntryN)
		dicIndex := sort.Search(dn, func(i int) bool {
			return totalEntryI < sums[i+1]
		})
		dic := dicts.DictList[dicIndex]
		relEntryI := totalEntryI - sums[dicIndex]
		slog.Debug("RandomEntry", "index", relEntryI, "dictName", dic.DictName())
		entry := dic.EntryByIndex(relEntryI)
		if entry == nil {
			slog.Error("ENTRY NOT FOUND", "index", relEntryI, "dictName", dic.DictName())
			return
		}
		entry.F_Score = 200
		result = NewSearchResult(
			entry, // res
			dic,
			conf,
			resultFlags,
		)
		result.materialize()
	})
	return result
}
