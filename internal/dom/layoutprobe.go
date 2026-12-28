package dom

import (
	"encoding/json"
	"os"
	"time"
)

// layoutProbe writes each layout a script forces, a line of JSON each, to the
// file LIGHT_LAYOUTS names. For measuring only: never to be merged.
type layoutProbe struct {
	out *os.File
	ms  float64
	// wrote counts the operations since the last such layout that may have
	// changed what is laid out, by name.
	wrote map[string]int
}

func (r *Runtime) probeOps() {
	if path := os.Getenv("LIGHT_LAYOUTS"); path != "" {
		r.probe.out, _ = os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	}
	r.probe.wrote = map[string]int{}

	r.ops["probeLaid"] = func(arguments) (any, error) { return r.probe.ms, nil }
	r.ops["probeSay"] = func(a arguments) (any, error) {
		line, _ := json.Marshal(map[string]any{
			"at":    time.Now().UnixMilli(),
			"asked": a.text(0),
			"ms":    r.probe.ms,
			"wrote": r.probe.wrote,
			"stack": a.text(1),
		})
		if r.probe.out != nil {
			_, _ = r.probe.out.Write(append(line, '\n'))
		}
		r.probe.ms, r.probe.wrote = 0, map[string]int{}

		return nothing()
	}
}
