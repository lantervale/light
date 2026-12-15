package main

import "testing"

func TestABinarysBuildInfoNamesLightsCommitAndEmbersVersion(t *testing.T) {
	text := `light: go1.27.0
	path	github.com/lantervale/light/cmd/light
	mod	github.com/lantervale/light	v0.2.10	
	dep	github.com/lantervale/ember	v0.2.3	h1:abc=
	build	vcs=git
	build	vcs.revision=41a5380f0d3a
	build	vcs.modified=true
`

	info := parseBuildInfo(text)

	if info.revision != "41a5380f0d3a" || !info.modified || info.ember != "v0.2.3" {
		t.Errorf("info %+v", info)
	}
	if devel := parseBuildInfo("\tdep\tgithub.com/lantervale/ember\t(devel)\t\n"); devel.ember != "(devel)" {
		t.Errorf("a workspace ember reads %q", devel.ember)
	}
}
