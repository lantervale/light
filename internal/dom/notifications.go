package dom

// Notifications are the system's notifications a page's scripts show
// (js/56-notifications.js).
type Notifications struct {
	// Permission is the page's: "default" while the person has not
	// answered, "granted" or "denied".
	Permission func() string
	// Ask asks the person whether the page may notify: the answer comes
	// by Permission, at a later frame.
	Ask func()
	// Show shows the notification the page numbered note.
	Show func(note int, title, body string)
}

// notificationOps are the operations of the page's notifications.
func (r *Runtime) notificationOps() {
	r.ops["notifyPermission"] = func(arguments) (any, error) { return r.notifyPermission(), nil }
	r.ops["notifyAsk"] = r.notifyAsk
	r.ops["notify"] = r.notify
}

// notifyPermission is the page's permission, denied for a page that may
// show no notification.
func (r *Runtime) notifyPermission() string {
	if r.host.Notifications == nil {
		return "denied"
	}
	return r.host.Notifications.Permission()
}

func (r *Runtime) notifyAsk(arguments) (any, error) {
	if r.host.Notifications != nil {
		r.host.Notifications.Ask()
	}
	return nothing()
}

func (r *Runtime) notify(a arguments) (any, error) {
	if r.host.Notifications == nil {
		return nothing()
	}
	note := int(a.number(0))
	title := a.text(1)
	body := a.text(2)
	r.host.Notifications.Show(note, title, body)

	return nothing()
}

// watchPermission tells the page's scripts, once a frame, of a change in
// their permission: what Notification.requestPermission() waits for.
func (r *Runtime) watchPermission() {
	permission := r.notifyPermission()
	if permission == r.permission {
		return
	}
	r.permission = permission
	r.enter("permission", permission)
}

// NotificationClicked tells the page's scripts, at the next frame, of a
// click on the notification it numbered note.
func (r *Runtime) NotificationClicked(note int) {
	r.waiting = append(r.waiting, func() { r.enter("noteClicked", note) })
}
