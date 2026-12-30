package main

import (
	"io/fs"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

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

	docs, err := findDocs(srcRoot)
	if err != nil {
		slog.Error("failed to find docs", "err", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		slog.Error("failed to create output directory", "err", err)
		os.Exit(1)
	}

	compiled := make([]doccompile.IndexEntry, 0, len(docs))
	for _, rel := range docs {
		srcPath := filepath.Join(srcRoot, filepath.FromSlash(rel))
		data, err := os.ReadFile(srcPath)
		if err != nil {
			slog.Error("failed to read doc", "path", srcPath, "err", err)
			os.Exit(1)
		}
		relOut := replaceDocExt(rel)
		outPath := filepath.Join(outDir, filepath.FromSlash(relOut))
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			slog.Error("failed to create doc output directory", "path", outPath, "err", err)
			os.Exit(1)
		}
		title, page, err := doccompile.Compile(rel, data)
		if err != nil {
			slog.Error("failed to compile doc", "path", srcPath, "err", err)
			os.Exit(1)
		}
		if err := os.WriteFile(outPath, page, 0o644); err != nil {
			slog.Error("failed to write doc", "path", outPath, "err", err)
			os.Exit(1)
		}
		compiled = append(compiled, doccompile.IndexEntry{
			RelOut: relOut,
			Title:  title,
		})
	}

	sort.Slice(compiled, func(i, j int) bool {
		ri, rj := docOrder(compiled[i].RelOut), docOrder(compiled[j].RelOut)
		if ri != rj {
			return ri < rj
		}
		return compiled[i].RelOut < compiled[j].RelOut
	})

	indexHTML := doccompile.RenderIndex(compiled)
	if err := os.WriteFile(filepath.Join(outDir, "index.html"), indexHTML, 0o644); err != nil {
		slog.Error("failed to write index", "err", err)
		os.Exit(1)
	}
}

func docOrder(rel string) int {
	switch rel {
	case "README.html":
		return 0
	case "doc/config.html":
		return 1
	case "doc/api.html":
		return 2
	case "doc/linux-scan-popup.html":
		return 3
	case "doc/mac-scan-popup.html":
		return 4
	case "doc/windows-scan-popup.html":
		return 5
	}
	if strings.HasPrefix(rel, "doc/releases/") {
		return 7
	}
	return 6
}

func findDocs(srcRoot string) ([]string, error) {
	var docs []string

	readmePath := filepath.Join(srcRoot, "README.md")
	if info, err := os.Stat(readmePath); err == nil && !info.IsDir() {
		docs = append(docs, "README.md")
	} else if err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	docDir := filepath.Join(srcRoot, "doc")
	err := filepath.WalkDir(docDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != docDir && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		switch strings.ToLower(filepath.Ext(p)) {
		case ".md", ".markdown", ".rst":
		default:
			return nil
		}
		rel, err := filepath.Rel(srcRoot, p)
		if err != nil {
			return err
		}
		docs = append(docs, filepath.ToSlash(rel))
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	sort.Strings(docs)
	return docs, nil
}

func replaceDocExt(rel string) string {
	ext := path.Ext(rel)
	if ext == "" {
		return rel + ".html"
	}
	return strings.TrimSuffix(rel, ext) + ".html"
}
