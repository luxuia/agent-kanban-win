//go:build !windows

package main

import (
	"os"
	"strings"
)

func systemLocaleChinese() bool {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		v := strings.ToLower(os.Getenv(k))
		if strings.HasPrefix(v, "zh") {
			return true
		}
	}
	return false
}
