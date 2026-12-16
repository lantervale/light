package devtools

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/pkg/content"
	"github.com/lantervale/light/pkg/netlog"
)

// columns are the table's, in their order: a row's cell of each is
// dt-<id>. File fills what the others leave.
//
//nolint:gochecknoglobals // a table
var columns = []Column{
	{ID: "status", Name: "Status", Width: 58},
	{ID: "method", Name: "Method", Width: 58},
	{ID: "domain", Name: domainColumn, Width: 160},
	{ID: "file", Name: "File"},
	{ID: "initiator", Name: "Initiator", Width: 160},
	{ID: "type", Name: "Type", Width: 62},
	{ID: "transferred", Name: "Transferred", Width: 86, Number: true},
	{ID: sizeID, Name: sizeColumn, Width: 78, Number: true},
	{ID: "duration", Name: "Duration", Width: 70, Number: true},
}

// besideDetails is how many columns show while the details do.
const besideDetails = 4

// kinds are the chips that choose the requests listed by what they are.
// There is none for WebSockets: light opens none.
//
//nolint:gochecknoglobals // a table
var kinds = []struct {
	name string
	kind netlog.Type
}{
	{"All", netlog.Any}, {"HTML", netlog.Document}, {"CSS", netlog.Stylesheet}, {"JS", netlog.Script},
	{"XHR", netlog.XHR}, {"Fonts", netlog.Font}, {"Images", netlog.Image}, {"Media", netlog.Media},
	{"Other", netlog.Other},
}

// network is the Network tab: the tab's requests as its netlog.Log has
// them, a row each, and the details of the selected one beside them.
type network struct {
	p     *Panel
	table *Table
	// width sizes the details beside the table, names the column of
	// their headers' names.
	width, names          *sizer
	filter, rows, details *ui.Node
	chips                 map[netlog.Type]*ui.Node
	// seen is the log's version as last listed.
	seen uint64
}

func newNetwork(p *Panel) Tool {
	table := p.Table("network", columns)
	table.Unsorts = true
	table.Sorted = func(column int, descending bool) {
		p.state.Sort = column + 1
		if descending {
			p.state.Sort = -p.state.Sort
		}
	}
	rows := table.Node()
	rows.SetAttr("id", "dt-rows")
	n := &network{p: p, table: table, chips: make(map[netlog.Type]*ui.Node), rows: rows,
		details: ui.Div(ui.ID("dt-details"))}
	n.width = p.paneSizer("network.details", edge{least: 240, most: 1600, left: true})
	n.names = p.sizer("network.names", edge{own: 130, least: 60, most: 600}, func(width int) string {
		return "width: " + strconv.Itoa(width) + "px"
	})
	n.filter = ui.Input(ui.ID("dt-filter"), ui.Placeholder("Filter URLs"), ui.Attr("aria-label", "Filter URLs"))
	ui.On(n.filter, ui.EventInput, func() {
		p.state.Filter = p.doc.Value(n.filter)
		n.list()
	})
	wipe := ui.Button(ui.ID("dt-clear"), ui.Class("dt-glyph"), ui.Attr("aria-label", "Clear"), p.Icon("clear"),
		ui.OnClick(func() {
			p.log.Clear()
			p.state.Selected = 0
			n.list()
		}))
	bar := ui.Div(ui.Class("dt-bar"), wipe, n.export(), ui.Label(ui.Class("dt-field"), p.Icon("filter"), n.filter),
		ui.Div(ui.Class("dt-rule")))
	for _, chip := range kinds {
		id := "dt-chip-" + string(chip.kind)
		if chip.kind == netlog.Any {
			id = "dt-chip-all"
		}
		n.chips[chip.kind] = p.Button(id, chip.name, func() { p.state.Kind = chip.kind })
		n.chips[chip.kind].AddClass("dt-chip")
		bar.Append(n.chips[chip.kind])
	}
	return Tool{Bar: bar, Body: ui.Div(ui.Class("dt-body"), n.rows, n.details), Show: n.show,
		Update: func(shown bool) {
			if shown && p.log.Version() != n.seen {
				n.list()
			}
		}}
}

func (n *network) show() {
	for kind, chip := range n.chips {
		toggle(chip, "chosen", kind == n.p.state.Kind)
	}
	if n.p.doc.Value(n.filter) != n.p.state.Filter {
		n.p.doc.SetValue(n.filter, n.p.state.Filter)
	}
	n.list()
}

// list fills the table with the requests the filters keep, in the order
// of the column chosen, the details of the selected one beside them,
// and sums them up in the footer.
func (n *network) list() {
	p := n.p
	n.seen = p.log.Version()
	all := p.log.Rows()
	kept := netlog.Filter(all, p.state.Filter, p.state.Kind)
	sort := p.state.Sort
	n.table.SortBy(max(sort, -sort)-1, sort < 0)
	rows := make([]Row, len(kept))
	for i, r := range kept {
		rows[i] = n.row(r)
	}
	n.table.Fill(rows)
	n.detail(all)
	p.SetFoot(summary(len(all), kept, p.log.Dropped()))
}

// row is a request's row of the table, a cell and a key each column.
func (n *network) row(r netlog.Row) Row {
	p := n.p
	domain := ui.Span(ui.Class("dt-domain"))
	if r.Secure() {
		domain.Append(p.Icon("lock"))
	}
	domain.Append(ui.Span(ui.Text(r.Host())))
	classes := []string{"dt-row"}
	if r.Failed() {
		classes = append(classes, "failed")
	}
	if r.Blocked {
		classes = append(classes, "blocked")
	}
	if !r.Failed() && r.Status >= 300 {
		classes = append(classes, "redirect")
	}
	if r.ID == p.state.Selected {
		classes = append(classes, "selected")
	}
	args := []ui.Arg{
		ui.ID(rowID + strconv.Itoa(r.ID)),
		ui.Class(classes...),
		ui.TabIndex(0),
		ui.OnClick(func() {
			p.state.Selected = r.ID
			n.list()
		}),
		ui.OnPointerEnter(func() { p.host.Point(r.Address) }),
		ui.OnPointerLeave(func() { p.host.Point("") }),
	}
	cells := []*ui.Node{
		n.status(r),
		ui.Span(ui.Class("dt-method"), ui.Text(r.Method)),
		domain,
		ui.Span(ui.Class("dt-file"), ui.Text(r.Name())),
		ui.Span(ui.Class("dt-initiator"), ui.Text(r.Initiator)),
		ui.Span(ui.Class("dt-type"), ui.Text(r.Kind())),
		ui.Span(ui.Class("dt-transferred"), ui.Text(transferred(r))),
		ui.Span(ui.Class("dt-size"), ui.Text(size(r.Size))),
		ui.Span(ui.Class("dt-duration"), ui.Text(took(r))),
	}
	keys := []Key{
		Number(float64(r.Status)),
		Text(r.Method),
		Text(r.Host()),
		Text(r.Name()),
		Text(r.Initiator),
		Text(r.Kind()),
		Number(float64(r.Transferred)),
		Number(float64(r.Size)),
		Number(float64(r.Took)),
	}
	return Row{Args: args, Cells: cells, Keys: keys}
}

// status is a row's first cell: the answer's code on the colour of its
// kind, a sign for a request that was blocked or got no answer, and
// nothing until one comes.
func (n *network) status(r netlog.Row) *ui.Node {
	cell := ui.Span(ui.Class("dt-status"))
	switch {
	case r.Blocked:
		cell.Append(n.p.Icon("blocked"))
	case r.Err != "":
		cell.Append(n.p.Icon("error"))
	case r.Status != 0:
		badge := ui.Span(ui.Class("dt-code"), ui.Text(strconv.Itoa(r.Status)))
		toggle(badge, "dt-moved", r.Status >= 300 && r.Status < 400)
		toggle(badge, "dt-bad", r.Status >= 400)
		cell.Append(badge)
	}
	return cell
}

// detail fills the details with the selected row's headers or response,
// the table beside them keeping its first columns only, and hides them
// when no row of all is selected.
func (n *network) detail(all []netlog.Row) {
	p := n.p
	at := slices.IndexFunc(all, func(r netlog.Row) bool { return r.ID == p.state.Selected })
	toggle(n.details, "shown", at >= 0)
	if at >= 0 {
		n.table.Narrow(besideDetails)
	} else {
		n.table.Narrow(0)
	}
	if at < 0 {
		p.state.Selected = 0
		fill(n.details)
		return
	}
	r := all[at]
	headers := p.Button("dt-headers", "Headers", func() { p.state.Response = false })
	response := p.Button("dt-response", "Response", func() { p.state.Response = true })
	headers.AddClass("dt-chip")
	response.AddClass("dt-chip")
	toggle(headers, "chosen", !p.state.Response)
	toggle(response, "chosen", p.state.Response)
	shown := ui.Div(ui.ID("dt-detail"))
	if p.state.Response {
		shown.Append(n.response(r)...)
	} else {
		shown.Append(headersOf(r, netlog.Chain(all, r.ID))...)
		shown.Append(connection(r, all)...)
		shown.Append(n.timing(r)...)
	}
	fill(n.details,
		ui.Div(ui.Class("dt-bar"), headers, response, ui.Div(ui.Class("dt-space")),
			ui.Button(ui.ID("dt-details-close"), ui.Class("dt-glyph"), ui.Attr("aria-label", "Close the details"),
				p.Icon("close"), ui.OnClick(func() {
					p.state.Selected = 0
					n.list()
				}))),
		shown)
	n.width.begin()
	n.width.size(n.details)
	n.details.Append(n.width.grip("dt-grip-network-details"))
	n.sizeNames(shown)
}

// sizeNames gives the names of the details' headers the width dragged,
// each with its divider.
func (n *network) sizeNames(shown *ui.Node) {
	n.names.begin()
	id := "dt-grip-network-names"
	shown.Walk(func(node *ui.Node) bool {
		if !node.HasClass("dt-name") {
			return true
		}
		node.AddClass("dt-gripped")
		n.names.size(node)
		node.Append(n.names.grip(id))
		id = ""
		return false
	})
}

// timing is when each step of the load of the tab's page ended, under
// the request that asked for it: nothing under any other.
func (n *network) timing(r netlog.Row) []*ui.Node {
	if n.p.host.Timing == nil || r.Type != netlog.Document {
		return nil
	}
	steps := n.p.host.Timing(r.Address)
	if len(steps) == 0 {
		return nil
	}
	out := []*ui.Node{ui.H4(ui.ID("dt-timing"), ui.Text("Timing of the page, since it was asked for"))}
	for _, step := range steps {
		out = append(out, pair(step[0], step[1]))
	}
	return out
}

// connection is how the request got to its server: on a connection
// of its own or one used before, by which protocol, how long after the
// page's own request, and how long each step took.
func connection(r netlog.Row, all []netlog.Row) []*ui.Node {
	if r.Remote == "" {
		return nil
	}
	how := "new"
	switch {
	case r.Reused && r.Idle:
		how = "used again, idle till then"
	case r.Reused:
		how = "used again"
	}
	out := []*ui.Node{ui.H4(ui.ID("dt-connection"), ui.Text("Connection")), pair("Connection", how)}
	if r.Proto != "" {
		out = append(out, pair("Protocol", r.Proto))
	}
	for _, page := range slices.Backward(all) {
		if page.ID < r.ID && page.Initiator == "navigation" && page.From == 0 {
			out = append(out, pair("Asked", millis(r.Started.Sub(page.Started))+" after the page"))
			break
		}
	}
	t := r.Timing()
	for _, step := range []struct {
		name string
		took time.Duration
	}{
		{"Waiting for a connection", t.Blocked}, {"Looking the name up", t.DNS}, {"Connecting", t.Connect},
		{"Of which TLS", t.TLS}, {"Sending", t.Send}, {"Waiting", t.Wait}, {"Receiving", t.Receive},
	} {
		if step.took >= 0 {
			out = append(out, pair(step.name, millis(step.took)))
		}
	}
	return out
}

func millis(d time.Duration) string { return fmt.Sprintf("%.1f ms", float64(d.Microseconds())/1000) }

func headersOf(r netlog.Row, chain []netlog.Row) []*ui.Node {
	out := []*ui.Node{ui.H4(ui.Text("General")), pair("Address", r.Address), pair("Method", r.Method),
		pair("Status", strings.TrimSpace(status(r)+" "+r.Reason)), pair("Initiator", r.Initiator)}
	if r.Err != "" {
		out = append(out, pair("Error", r.Err))
	}
	if r.Remote != "" {
		out = append(out, pair("Remote address", r.Remote))
	}
	for _, hop := range chain {
		if hop.ID < r.ID {
			out = append(out, pair("Redirected from", hop.Address))
		}
	}
	out = append(out, ui.H4(ui.Text("Response headers")))
	out = append(out, pairs(r.Response)...)
	out = append(out, ui.H4(ui.Text("Request headers")))
	return append(out, pairs(r.Request)...)
}

func pairs(header map[string][]string) []*ui.Node {
	var out []*ui.Node
	for _, name := range slices.Sorted(maps.Keys(header)) {
		out = append(out, pair(name, strings.Join(header[name], ", ")))
	}
	return out
}

func pair(name, value string) *ui.Node {
	return ui.Div(ui.Class("dt-pair"), ui.Span(ui.Class("dt-name"), ui.Text(name)),
		ui.Span(ui.Class("dt-value"), ui.Text(value)))
}

// response is what a row keeps of its body: text as it was sent, a
// picture drawn, and for the rest what it is.
func (n *network) response(r netlog.Row) []*ui.Node {
	preview := ui.Pre(ui.ID("dt-preview"))
	out := []*ui.Node{preview}
	switch kind, media := content.Of(r.Response.Get("Content-Type"), r.Preview, r.Address); {
	case len(r.Preview) == 0:
		out = []*ui.Node{ui.Div(ui.Class("dt-none"), ui.Text("This request has no body to show."))}
	case kind == content.Picture && r.Done && !r.Truncated:
		name := "netlog:" + strconv.Itoa(r.ID)
		n.p.host.Serve(name, content.Drawable(r.Preview))
		preview.Append(ui.Img(ui.Attr("src", name), ui.Attr("alt", r.Name())))
	case kind == content.Page || kind == content.Text:
		preview.SetText(content.Spaced(string(r.Preview)))
	default:
		out = []*ui.Node{ui.Div(ui.Class("dt-none"), ui.Text("No preview of "+media+"."))}
	}
	if r.Truncated {
		out = append(out, ui.Div(ui.Class("dt-none"),
			ui.Text(fmt.Sprintf("Cut at %s: a row keeps no more of a body.", size(netlog.PreviewCap)))))
	}
	return out
}

func status(r netlog.Row) string {
	switch {
	case r.Blocked:
		return "(blocked)"
	case r.Err == "cancelled":
		return "(cancelled)"
	case r.Err != "":
		return "(failed)"
	case r.Status == 0:
		return "(pending)"
	}
	return strconv.Itoa(r.Status)
}

// transferred is what the server sent of a row, or why it sent nothing.
func transferred(r netlog.Row) string {
	switch {
	case r.Blocked:
		return "Blocked"
	case r.Err == "cancelled":
		return "Cancelled"
	case r.Err != "" && r.Status == 0:
		return "Failed"
	}
	return size(r.Transferred)
}

func size(bytes int64) string {
	switch {
	case bytes < 1000:
		return fmt.Sprintf("%d B", bytes)
	case bytes < 1000*1000:
		return fmt.Sprintf("%.2f kB", float64(bytes)/1000)
	}
	return fmt.Sprintf("%.2f MB", float64(bytes)/(1000*1000))
}

func took(r netlog.Row) string {
	if ms := r.Took.Milliseconds(); ms < 1000 {
		return fmt.Sprintf("%d ms", ms)
	}
	return fmt.Sprintf("%.2f s", r.Took.Seconds())
}

// summary is the footer: how many requests are listed, of how many, the
// bytes sent of those read and the time to the last answer, and how
// many went past the cap.
func summary(all int, kept []netlog.Row, dropped int) string {
	if all == 0 && dropped == 0 {
		return "No requests"
	}
	total := netlog.Totals(kept)
	count := counted(all, "request")
	if len(kept) != all {
		count = fmt.Sprintf("%d of %s", len(kept), count)
	}
	text := fmt.Sprintf("%s · %s / %s transferred · Finish: %s", count, size(total.Bytes), size(total.Transferred),
		took(netlog.Row{Took: total.Took}))
	if dropped > 0 {
		text += fmt.Sprintf(" · %d older requests dropped", dropped)
	}
	return text
}
