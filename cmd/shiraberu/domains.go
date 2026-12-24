package main

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jim-ww/shiraberu"
)

// domainLists holds the block and boost domain patterns given by flags and files.
// Files are read again when they change.
type domainLists struct {
	block, boost domainList
}

func newDomainLists(blockFlag, blockFile, boostFlag, boostFile string) (*domainLists, error) {
	d := &domainLists{
		block: domainList{flag: blockFlag, file: blockFile},
		boost: domainList{flag: boostFlag, file: boostFile},
	}
	if _, err := d.block.get(); err != nil {
		return nil, err
	}
	if _, err := d.boost.get(); err != nil {
		return nil, err
	}
	return d, nil
}

// option returns the search option applying the current patterns, or nil if there are none.
// If a file can't be read, its previous patterns are kept.
func (d *domainLists) option() shiraberu.Option {
	block, err := d.block.get()
	if err != nil {
		log.Print(err)
	}
	boost, err := d.boost.get()
	if err != nil {
		log.Print(err)
	}
	if len(block) == 0 && len(boost) == 0 {
		return nil
	}
	return shiraberu.WithDomainRules(block, boost)
}

type domainList struct {
	flag, file string

	mu       sync.Mutex
	modTime  time.Time // of file when last read, zero if missing
	patterns []string
	loaded   bool
}

// get returns the patterns of the flag and the file, reading the file if it changed.
func (l *domainList) get() ([]string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	var modTime time.Time
	if fi, err := os.Stat(l.file); err == nil {
		modTime = fi.ModTime()
	}
	if l.loaded && modTime.Equal(l.modTime) {
		return l.patterns, nil
	}
	patterns, err := domainPatterns(l.flag, l.file)
	if err != nil {
		return l.patterns, err
	}
	l.patterns, l.modTime, l.loaded = patterns, modTime, true
	return patterns, nil
}

// domainPatterns returns the patterns of the comma-separated list and of the file
// at path, one per line with "#" starting a comment. A missing file is ignored.
func domainPatterns(list, path string) ([]string, error) {
	patterns := []string{}
	for p := range strings.SplitSeq(list, ",") {
		if p = strings.TrimSpace(p); p != "" {
			patterns = append(patterns, p)
		}
	}
	if err := checkPatterns(patterns, "flag"); err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return patterns, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fromFile := []string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line, _, _ := strings.Cut(sc.Text(), "#")
		if line = strings.TrimSpace(line); line != "" {
			fromFile = append(fromFile, line)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if err := checkPatterns(fromFile, path); err != nil {
		return nil, err
	}
	return slices.Concat(patterns, fromFile), nil
}

func checkPatterns(patterns []string, source string) error {
	for _, p := range patterns {
		if !shiraberu.ValidDomainPattern(p) {
			return fmt.Errorf("invalid domain pattern %q in %s", p, source)
		}
	}
	return nil
}
