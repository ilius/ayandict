//go:build darwin

package utils

import "os/exec"

func OpenInDefaultBrowser(url string) error {
	return startDetached(exec.Command("open", url))
}
