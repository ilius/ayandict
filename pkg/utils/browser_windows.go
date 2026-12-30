//go:build windows

package utils

import "os/exec"

func OpenInDefaultBrowser(url string) error {
	return startDetached(exec.Command("cmd", "/c", "start", "", url))
}
