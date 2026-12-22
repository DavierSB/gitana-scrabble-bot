package kit

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

func linkData() (string, error) {
	if err := requireLexicon(); err != nil {
		return "", err
	}
	data := filepath.Join(Root(), "data")
	for name, target := range dataLinks() {
		if err := link(filepath.Join(data, name), target); err != nil {
			return "", err
		}
	}
	return data, nil
}

func Root() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Dir(filepath.Dir(file))
}

func requireLexicon() error {
	for _, extension := range []string{".kwg", ".klv2"} {
		path := filepath.Join(lexiconDir(), Lexicon+extension)
		if _, err := os.Stat(path); err != nil {
			return fmt.Errorf("falta %s: el léxico no se distribuye con este repositorio (ver lexicon/README.md)", path)
		}
	}
	return nil
}

func lexiconDir() string {
	return filepath.Join(Root(), "lexicon")
}

func dataLinks() map[string]string {
	macondo := filepath.Join(Root(), "third_party", "macondo", "data")
	return map[string]string{
		"lexica/gaddag":       lexiconDir(),
		"letterdistributions": filepath.Join(macondo, "letterdistributions"),
		"strategy":            filepath.Join(macondo, "strategy"),
	}
}

func link(path, target string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.Symlink(target, path); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	return nil
}
