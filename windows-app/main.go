// B-Side Records for Windows. Keeps the game in the user's app data folder, looks for a newer build
// if an update address was set, and opens the game in its own window with Edge or Chrome.
package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

//go:embed index.html
var game []byte

var (
	build      = "1" // this program's own copy of the game
	updateBase = "https://raw.githubusercontent.com/NabekiaGames/B-Side-Records/main" // folder with version.txt and index.html
)

const title = "<title>B-Side Records</title>"

func get(url string, wait time.Duration, limit int64) ([]byte, error) {
	r, err := (&http.Client{Timeout: wait}).Get(url)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("status %d", r.StatusCode)
	}
	return io.ReadAll(io.LimitReader(r.Body, limit))
}

// save writes through a temporary file, so a crash never leaves half a game behind
func save(path string, b []byte) error {
	tmp := path + ".new"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// prepare makes sure the newest build is on disk and returns its path and number
func prepare(dir, base string) (string, int, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", 0, err
	}
	page, note := filepath.Join(dir, "index.html"), filepath.Join(dir, "build.txt")
	mine, _ := strconv.Atoi(build)
	have := 0
	if b, err := os.ReadFile(note); err == nil {
		have, _ = strconv.Atoi(strings.TrimSpace(string(b)))
	}
	if _, err := os.Stat(page); err != nil {
		have = 0
	}
	put := func(b []byte, n int) error {
		if err := save(page, b); err != nil {
			return err
		}
		have = n
		return save(note, []byte(strconv.Itoa(n)))
	}
	if have < mine {
		if err := put(game, mine); err != nil {
			return "", 0, err
		}
	}
	if strings.HasPrefix(base, "https://") || strings.HasPrefix(base, "http://127.0.0.1") {
		if b, err := get(base+"/version.txt", 3*time.Second, 200); err == nil {
			f := strings.Fields(string(b)) // build number, then the page's sha256
			if len(f) == 2 {
				if n, err := strconv.Atoi(f[0]); err == nil && n > have {
					if p, err := get(base+"/index.html", 20*time.Second, 16<<20); err == nil {
						sum := sha256.Sum256(p)
						if hex.EncodeToString(sum[:]) == strings.ToLower(f[1]) && strings.Contains(string(p), title) {
							_ = put(p, n)
						}
					}
				}
			}
		}
	}
	return page, have, nil
}

func fileURL(p string) string {
	p = filepath.ToSlash(p)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return "file://" + strings.NewReplacer("%", "%25", " ", "%20", "#", "%23", "?", "%3F").Replace(p)
}

func main() {
	root, err := os.UserConfigDir()
	if v := os.Getenv("LOCALAPPDATA"); v != "" {
		root = v
	} else if err != nil {
		root = os.TempDir()
	}
	root = filepath.Join(root, "B-Side Records")
	page, n, err := prepare(filepath.Join(root, "game"), updateBase)
	if err != nil {
		tell("B-Side Records could not start: " + err.Error())
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--check" { // for testing: prepare only
		fmt.Println(n, page)
		return
	}
	for _, b := range browsers() {
		if _, err := os.Stat(b); err != nil {
			continue
		}
		c := exec.Command(b, "--app="+fileURL(page), "--user-data-dir="+filepath.Join(root, "window"), "--window-size=1240,860", "--no-first-run", "--no-default-browser-check")
		if c.Start() == nil {
			return
		}
	}
	if err := openAny(page); err != nil {
		tell("No web browser was found to show the game.")
	}
}
