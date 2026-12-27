package dom

import (
	"encoding/json"
	"os"
	"sync"
	"time"
)

type counted struct {
	Calls int
	In    time.Duration
}

var counts struct {
	sync.Mutex
	by   map[string]*counted
	once sync.Once
}

func countCall(name string, took time.Duration) {
	counts.once.Do(func() {
		go func() {
			for {
				time.Sleep(500 * time.Millisecond)
				counts.Lock()
				data, _ := json.Marshal(counts.by)
				counts.Unlock()
				_ = os.WriteFile(os.Getenv("LIGHT_COUNTS"), data, 0o600)
			}
		}()
	})
	counts.Lock()
	defer counts.Unlock()
	if counts.by == nil {
		counts.by = map[string]*counted{}
	}
	if counts.by[name] == nil {
		counts.by[name] = &counted{}
	}
	counts.by[name].Calls++
	counts.by[name].In += took
}
