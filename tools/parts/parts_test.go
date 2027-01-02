package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/web"
)

func TestAPageCouldShowOnceItsHeadsPartsCame(t *testing.T) {
	page := func(parts ...web.Part) web.Waited { return web.Waited{Parts: parts} }
	head := web.Part{Place: web.InHead, Ms: 40}
	body := web.Part{Place: web.InBody, Ms: 70}
	late := web.Part{Place: web.Late, Ms: 100}

	assert.InDelta(t, 60, sooner(page(head, body, late)), 0.01)
	assert.InDelta(t, 30, sooner(page(head, body)), 0.01)
	assert.InDelta(t, 100, sooner(page(late)), 0.01)
	assert.Zero(t, sooner(page(head)))
	assert.Zero(t, sooner(page()))
}
