//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package script_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/lantervale/light/pkg/script"
)

// BenchmarkAHostCall is a script calling a bound function that does
// nothing, with the arguments light's DOM calls give: a name and a
// node's number. It reports the CPU time of one call.
func BenchmarkAHostCall(b *testing.B) {
	ctx, err := script.New(script.Options{Budget: time.Minute})
	if err != nil {
		b.Fatal(err)
	}
	defer ctx.Close()
	err = ctx.Bind("host", func([]any) (any, error) { return true, nil })
	if err != nil {
		b.Fatal(err)
	}
	source := `for (let i = 0; i < ` + strconv.Itoa(b.N) + `; ++i) host("connected", 12)`
	began := cpu()
	b.ResetTimer()
	_, err = ctx.Run(source, "bench.js")
	if err != nil {
		b.Fatal(err)
	}
	b.StopTimer()
	used := cpu() - began
	b.ReportMetric(float64(used.Nanoseconds())/float64(b.N), "cpu-ns/op")
}
