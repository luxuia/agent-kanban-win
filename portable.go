package main

// Portable filesystem helpers. The upstream code shells out to `cp -R`
// (and `cp -cR` for APFS clones on macOS), which does not exist on Windows.
// Doing the copy in Go keeps every platform on the same path.

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// posixShell finds a shell for setup.sh. On Windows, Git for Windows ships
// one but does not put it on PATH; its WindowsApps `bash.exe` is a stub that
// fails when WSL is absent, so look at the Git install first.
func posixShell() (string, error) {
	if p, err := exec.LookPath("sh"); err == nil {
		return p, nil
	}
	if runtime.GOOS == "windows" {
		for _, p := range []string{
			`C:\Program Files\Git\usr\bin\sh.exe`,
			`C:\Program Files\Git\bin\bash.exe`,
			`C:\Program Files (x86)\Git\usr\bin\sh.exe`,
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "Git", "usr", "bin", "sh.exe"),
		} {
			if p != "" {
				if _, err := os.Stat(p); err == nil {
					return p, nil
				}
			}
		}
	}
	if p, err := exec.LookPath("bash"); err == nil {
		return p, nil
	}
	return "", errors.New("no POSIX shell found")
}

// posixEnv makes the shell's own bin directory the first PATH entry on
// Windows, so setup.sh can call basename, mkdir and the rest of coreutils.
func posixEnv(shell string, env []string) []string {
	if runtime.GOOS != "windows" {
		return env
	}
	dir := filepath.Dir(shell)
	for i, kv := range env {
		if strings.HasPrefix(kv, "PATH=") {
			env[i] = "PATH=" + dir + ";" + kv[len("PATH="):]
			return env
		}
	}
	return append(env, "PATH="+dir)
}

// openURL opens a link in the system browser on every platform.
func openURL(url string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("cmd", "/c", "start", "", url).Run()
	case "darwin":
		return exec.Command("open", url).Run()
	default:
		return exec.Command("xdg-open", url).Run()
	}
}

var windowsVar = regexp.MustCompile(`%([^%]+)%`)

// mergeWindowsPath gives a GUI app the PATH a fresh cmd.exe would see. A
// process started by a launcher can inherit a stale PATH even though the
// user's CLI installers already updated the registry (Qoder puts qodercli.exe
// in ~/.qoder/bin/qodercli, for example). Missing entries are appended; the
// inherited PATH keeps priority.
func mergeWindowsPath() {
	current := os.Getenv("PATH")
	seen := map[string]bool{}
	has := func(dir string) bool {
		key := strings.ToLower(filepath.Clean(dir))
		if seen[key] {
			return true
		}
		seen[key] = true
		for _, p := range filepath.SplitList(current) {
			if strings.EqualFold(filepath.Clean(p), filepath.Clean(dir)) {
				return true
			}
		}
		return false
	}
	var add []string
	appendDir := func(dir string) {
		if dir != "" && !has(dir) {
			add = append(add, dir)
		}
	}

	for _, key := range []string{
		`HKCU\Environment`,
		`HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Environment`,
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		out, err := command(ctx, "", "reg", "query", key, "/v", "Path").Output()
		cancel()
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(out), "\n") {
			i := strings.Index(line, "REG_")
			if i < 0 {
				continue
			}
			rest := line[i:]
			j := strings.IndexAny(rest, " \t")
			if j < 0 {
				continue
			}
			value := strings.TrimSpace(rest[j:])
			value = windowsVar.ReplaceAllStringFunc(value, func(m string) string {
				return os.Getenv(strings.Trim(m, "%"))
			})
			for _, dir := range filepath.SplitList(value) {
				appendDir(dir)
			}
		}
	}

	home, _ := os.UserHomeDir()
	for _, dir := range []string{
		filepath.Join(home, ".qoder", "bin", "qodercli"),
		filepath.Join(home, ".qoder", "entry"),
		filepath.Join(home, ".qoder-cn", "bin", "qoderclicn"),
		filepath.Join(home, ".local", "bin"),
	} {
		if _, err := os.Stat(dir); err == nil {
			appendDir(dir)
		}
	}
	if len(add) > 0 {
		os.Setenv("PATH", current+string(os.PathListSeparator)+strings.Join(add, string(os.PathListSeparator)))
	}
}

// copyTree copies src to dst: a file to a file, a directory recursively,
// and a symlink as a symlink. dst's parent must already exist.
func copyTree(src, dst string) error {
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	switch {
	case info.Mode()&os.ModeSymlink != 0:
		target, err := os.Readlink(src)
		if err != nil {
			return err
		}
		if err := os.Remove(dst); err != nil && !os.IsNotExist(err) {
			return err
		}
		return os.Symlink(target, dst)
	case info.IsDir():
		if err := os.MkdirAll(dst, info.Mode().Perm()); err != nil {
			return err
		}
		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if err := copyTree(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
				return err
			}
		}
		return nil
	default:
		in, err := os.Open(src)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
		if err != nil {
			return err
		}
		_, err = io.Copy(out, in)
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		return err
	}
}
