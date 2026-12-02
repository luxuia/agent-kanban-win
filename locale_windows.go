//go:build windows

package main

import "syscall"

// systemLocaleChinese reads the Windows UI language and the system locale.
// MyGo follows the UI language; a Chinese system locale (for non-Unicode
// programs) is a strong signal too, so either one being Chinese is enough.
func systemLocaleChinese() bool {
	k := syscall.NewLazyDLL("kernel32.dll")
	for _, name := range []string{"GetUserDefaultUILanguage", "GetSystemDefaultLCID"} {
		p := k.NewProc(name)
		if p.Find() != nil {
			continue
		}
		r, _, _ := p.Call()
		if uint16(r)&0xff == 0x04 { // LANG_CHINESE
			return true
		}
	}
	return false
}
