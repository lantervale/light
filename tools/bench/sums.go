package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/lantervale/light/tools/internal/recording"
)

// sumsFile is the list of checksums of a corpus: one line a recording,
// the SHA-256 of its answers then the recording's name, as sha256sum
// prints them. The one in tools/bench is the gate machine's corpus; the
// one in a corpus folder is that corpus's own.
const sumsFile = "corpus.sum"

// checksum is the SHA-256 of the file at path, in hex.
func checksum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()

	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

// corpusSums is the checksum of every recording in dir that has answers,
// by the recording's name.
func corpusSums(dir string, pages []Page) (map[string]string, error) {
	sums := map[string]string{}
	for _, p := range recordings(pages) {
		path := recording.Path(filepath.Join(dir, p.Recording))
		if _, err := os.Stat(path); err != nil {
			continue
		}
		sum, err := checksum(path)
		if err != nil {
			return nil, err
		}
		sums[p.Recording] = sum
	}

	return sums, nil
}

// formatSums writes sums as the sums file holds them, by name.
func formatSums(sums map[string]string) string {
	names := make([]string, 0, len(sums))
	for name := range sums {
		names = append(names, name)
	}
	sort.Strings(names)

	var b strings.Builder
	for _, name := range names {
		fmt.Fprintf(&b, "%s  %s/%s\n", sums[name], name, recording.File)
	}

	return b.String()
}

// parseSums reads a sums file.
func parseSums(r io.Reader) (map[string]string, error) {
	sums := map[string]string{}
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, fmt.Errorf("bench: a sums line is a checksum and a path: %q", line)
		}
		name := strings.TrimSuffix(fields[1], "/"+recording.File)
		sums[name] = fields[0]
	}

	return sums, scanner.Err()
}

// writeSums writes the sums of the corpus in dir beside its recordings.
func writeSums(dir string, pages []Page) error {
	sums, err := corpusSums(dir, pages)
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, sumsFile), []byte(formatSums(sums)), 0o600)
}

// sumsDiffer says which recordings of have differ from want, or are
// missing from either, by name.
func sumsDiffer(have, want map[string]string) []string {
	var differ []string
	for name, sum := range want {
		if have[name] != sum {
			differ = append(differ, name)
		}
	}
	for name := range have {
		if _, known := want[name]; !known {
			differ = append(differ, name)
		}
	}
	sort.Strings(differ)

	return differ
}
