// Package recording is the file a replay recording keeps its answers in:
// what tools/replay records and serves again, and what tools/bench writes
// for the pages no host serves, ember's kit pages.
package recording

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// File is the name of the answers in a recording's folder.
const File = "answers.json"

// Answer is what a host answered a request: its status, headers and body,
// First the time its headers took to come and Last the time its body ended.
type Answer struct {
	Status int           `json:"status"`
	Header http.Header   `json:"header"`
	Body   []byte        `json:"body"`
	First  time.Duration `json:"first"`
	Last   time.Duration `json:"last"`
}

// Key names a request in a recording: its method and its https address.
func Key(method, host, requestURI string) string {
	return method + " https://" + host + requestURI
}

// Path is where dir keeps its answers.
func Path(dir string) string {
	return filepath.Join(dir, File)
}

// Save writes kept to dir's answers.
func Save(dir string, kept map[string]Answer) error {
	data, err := json.Marshal(kept)
	if err != nil {
		return err
	}

	return os.WriteFile(Path(dir), data, 0o600)
}

// Load reads dir's answers.
func Load(dir string) (map[string]Answer, error) {
	data, err := os.ReadFile(Path(dir))
	if err != nil {
		return nil, err
	}

	kept := map[string]Answer{}
	err = json.Unmarshal(data, &kept)
	if err != nil {
		return nil, err
	}

	return kept, nil
}
