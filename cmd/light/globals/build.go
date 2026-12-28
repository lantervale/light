// Package globals holds what light's commands share of the command
// line: the build and the folders.
package globals

import "fmt"

// Build is the light that was built.
type Build struct {
	Name, Version, Commit, Date string
	// Ember is the commit of the workspace's ember it was built with, ""
	// when the build did not say.
	Ember string
}

func (b Build) String() string {
	if b.Ember != "" {
		return fmt.Sprintf("%s %s (%s, %s, ember %s)", b.Name, b.Version, b.Commit, b.Date, b.Ember)
	}

	return fmt.Sprintf("%s %s (%s, %s)", b.Name, b.Version, b.Commit, b.Date)
}
