package dom

import "maps"

// opRemove is the operation that takes a node out of its parent.
const opRemove = "remove"

// table is every operation scripts ask of light, by its name.
func (r *Runtime) table() map[string]op {
	ops := map[string]op{}
	for _, part := range r.tableParts() {
		maps.Copy(ops, part)
	}

	return ops
}

// tableParts are the operations of the table by what they reach, no
// name in two of them.
func (r *Runtime) tableParts() []map[string]op {
	return []map[string]op{
		r.treeOps(),
		r.elementOps(),
		r.windowOps(),
		r.otherOps(),
		r.objectOps(),
	}
}

// treeOps are the operations of the tree (tree.go).
func (r *Runtime) treeOps() map[string]op {
	return map[string]op{
		"doc":           r.document,
		"top":           r.topLevel,
		"tag":           r.of(r.tag),
		"parent":        r.of(r.parent),
		"children":      r.of(r.children),
		"child":         r.of(r.child),
		"holdsAny":      r.of(r.holdsAny),
		"elementCount":  r.of(r.elementCount),
		"sibling":       r.of(r.sibling),
		"connected":     r.of(r.isConnected),
		"contains":      r.of(r.contains),
		"above":         r.of(r.above),
		"treeTop":       r.of(r.treeTop),
		"compare":       r.of(r.compare),
		"create":        r.create,
		"createNamed":   r.createNamed,
		"createText":    r.createText,
		"createComment": r.createComment,
		"insert":        r.of(r.insert),
		"batch":         r.batch,
		opRemove:        r.of(r.remove),
		"clone":         r.of(r.clone),
		"content":       r.of(r.content),
		"text":          r.of(r.text),
		"setText":       r.of(r.setText),
		"html":          r.of(r.html),
		"setHTML":       r.of(r.setHTML),
		"fragment":      r.fragment,
		"query":         r.query,
		"matches":       r.of(r.matches),
		"closest":       r.of(r.closest),
		"drawn":         r.of(r.drawn),
		"formOf":        r.of(r.formOf),
		"strayFields":   r.strayFields,
		"byId":          r.byID,
		"byName":        r.byName,
		"base":          r.base,
		"global":        r.global,
		"handles":       r.held,
		"keeper":        r.keptBy,
		"release":       r.let,
		"unnumber":      r.unnumber,
		"async":         r.of(r.async),
		"nonce":         r.of(r.nonce),
		"handlerMade":   r.handlerMade,
		"timerRuns":     r.timerRuns,
	}
}

// elementOps are the operations of elements (element.go).
func (r *Runtime) elementOps() map[string]op {
	return map[string]op{
		"attr":             r.of(r.attr),
		"setAttr":          r.of(r.setAttr),
		"removeAttr":       r.of(r.removeAttr),
		"attrs":            r.of(r.attrs),
		"attribute":        r.of(r.attribute),
		"validity":         r.validityTold,
		"value":            r.on(r.value),
		"setValue":         r.on(r.setValue),
		checked:            r.of(r.checked),
		"setChecked":       r.of(r.setChecked),
		"resetChecked":     r.of(r.resetChecked),
		"indeterminate":    r.of(r.indeterminate),
		"setIndeterminate": r.of(r.setIndeterminate),
		"chosen":           r.on(r.chosen),
		"choose":           r.on(r.choose),
		"rechoose":         r.on(r.rechoose),
		"resetChoice":      r.on(r.resetChoice),
		"byHand":           r.of(r.byHand),
		"turn":             r.of(r.turn),
		"isChosen":         r.of(r.isChosen),
		"options":          r.of(r.options),
		"leavesChosen":     r.of(r.leavesChosen),
		"markChanged":      r.on(r.markChanged),
		"carried":          r.carry,
		"selectedText":     r.selectedText,
		"selectedEnds":     r.selectedEnds,
		"selectText":       r.of(r.selectText),
		"selectNoText":     r.selectNoText,
		"selection":        r.on(r.selection),
		"tellsCaret":       r.on(r.tellsCaret),
		selects:            r.on(r.selectRange),
		"focus":            r.on(r.focus),
		"blur":             r.on(r.blur),
		"active":           r.active,
		"activate":         r.on(r.activated),
		submit:             r.on(r.submitForm),
		"formCharset":      r.on(r.formCharset),
		"sendHeld":         r.on(r.sendHeld),
		"closesDialogs":    r.closesDialogs,
		"box":              r.on(r.box),
		"boxes":            r.on(r.boxes),
		"textRects":        r.on(r.textRects),
		"clientBox":        r.of(r.clientBox),
		"laid":             r.on(r.laid),
		"reveal":           r.on(r.reveal),
		"scrolled":         r.on(r.scrolled),
		"scroller":         r.on(r.scroller),
		"scrolls":          r.on(r.scrolls),
		"scrollTo":         r.on(r.scrollTo),
		"scrollBy":         r.on(r.scrollBy),
		"at":               r.at,
		"allAt":            r.allAt,
		"caretAt":          r.caretAt,

		"setCapture":     r.of(r.setCapture),
		"releaseCapture": r.of(r.releaseCapture),
		"hasCapture":     r.of(r.hasCapture),
	}
}

// windowOps are the operations of the window (window.go).
func (r *Runtime) windowOps() map[string]op {
	return map[string]op{
		"viewport":     r.viewport,
		"heed":         r.heed,
		"watchSight":   r.watchSight,
		"watchSize":    r.watchSize,
		"unwatch":      r.unwatch,
		"media":        r.media,
		"watchMedia":   r.watchMedia,
		"unwatchMedia": r.unwatchMedia,
		"viewAt":       r.viewAt,
		"viewKept":     r.viewKept,
		"viewExtent":   r.viewExtent,
		"viewTo":       r.viewTo,
		"viewBy":       r.viewBy,
		"title":        r.title,
		"setTitle":     r.setTitle,
		"cookie":       r.cookie,
		"setCookie":    r.setCookie,
		"canCookie":    r.cookieEnabled,
		"log":          r.log,
		"refill":       r.refill,
		"clear":        r.clear,
		"timerStopped": r.timerStopped,
		"uncaught":     r.uncaught,
		"unhandled":    r.unhandled,
		"where":        r.where,
		"now":          func(arguments) (any, error) { return r.now(), nil },
		"promises":     func(arguments) (any, error) { r.ctx.Promises(); return nothing() },
		"address":      func(arguments) (any, error) { return r.page.Address, nil },
		"navigator":    r.navigator,
		"around":       r.around,
		"pixelRatio":   func(arguments) (any, error) { return r.pixelRatio(), nil },
		"navigate":     r.navigate,
		"reload":       r.reload,
		"history":      r.history,
		"go":           r.travel,
		"url":          parsed,
		"urlWith":      changed,
		"fetch":        r.fetch,
		"abortFetch":   r.abort,
		"storage":      r.storage,
		"atob":         atob,
		"btoa":         btoa,
		"base64":       inBase64,
		"utf8":         utf8Into,
		"text8":        decoded,
		"body":         r.answered,
		"random":       random,
	}
}

// otherOps are the operations of the other windows, the questions asked
// of the user, the documents scripts make, the site's databases and the
// assistant.
func (r *Runtime) otherOps() map[string]op {
	return map[string]op{
		// the other windows (windows.go)
		"window":    r.window,
		"channel":   r.port,
		"broadcast": r.broadcast,
		"origin":    func(arguments) (any, error) { return r.origin(), nil },
		"sandbox":   func(arguments) (any, error) { return []bool{r.host.Sandboxed.Opaque, r.host.Sandboxed.NoModals}, nil },
		// alert, confirm and prompt (asking.go)
		"ask": r.ask,
		// the documents scripts make (documents.go)
		"document": r.documents,
		// the site's databases (indexeddb.go)
		"idb": r.idb,
		// the Translator and LanguageDetector APIs (translator.go)
		"assistant": r.assistant,
	}
}
