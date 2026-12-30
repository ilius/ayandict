//go:build !windows && !darwin

package utils

import (
	"os"
	"os/exec"
	"strings"
)

func OpenInDefaultBrowser(url string) error {
	if browser := os.Getenv("BROWSER"); browser != "" {
		for entry := range strings.SplitSeq(browser, ":") {
			entry = strings.TrimSpace(entry)
			if entry == "" {
				continue
			}
			var args []string
			if strings.Contains(entry, "%s") {
				args = strings.Fields(strings.ReplaceAll(entry, "%s", url))
			} else {
				args = append(strings.Fields(entry), url)
			}
			if len(args) == 0 {
				continue
			}
			if err := startDetached(exec.Command(args[0], args[1:]...)); err == nil {
				return nil
			}
		}
	}
	output, err := exec.Command("xdg-settings", "get", "default-web-browser").Output()
	if err == nil {
		desktop := strings.TrimSpace(string(output))
		if desktop != "" && desktop != "default" {
			if err := exec.Command("gtk-launch", desktop, url).Run(); err == nil {
				return nil
			}
		}
	}
	return startDetached(exec.Command("xdg-open", url))
}
