//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package script

import v8 "github.com/lantervale/v8go-tommie"

// boolean is true or false as the engine's, made once per context: each
// value made is a call into the engine, and another to release it.
func (c *context) boolean(b bool) (*v8.Value, error) {
	kept := &c.no
	if b {
		kept = &c.yes
	}
	if *kept == nil {
		made, err := v8.NewValue(c.iso, b)
		if err != nil {
			return nil, err
		}
		*kept = made
	}
	return *kept, nil
}
