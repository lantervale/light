package app //nolint:testpackage // the question is checked against the screen's label, card and settings

import (
	"strings"
	"testing"

	"github.com/lantervale/light/pkg/config"
)

func TestASiteAskingToNotifyIsAnsweredFromTheAddressField(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", "<title>Mail</title>")})
	s := show(t)
	s.visit(srv.URL + "/")
	origin := originOf(srv.URL + "/")
	if s.notifyAsk.label.HasClass("shown") {
		t.Fatal("the label shows before the site asked")
	}
	s.askNotifications(origin)
	s.frame()
	if !s.notifyAsk.label.HasClass("shown") {
		t.Fatal("no label while the site asks")
	}
	s.click("notify-label")
	if !s.notifyAskOpen() {
		t.Fatal("the label opened no card")
	}
	if got := s.node("notify-ask-title").Text(); !strings.Contains(got, "asks to show notifications") {
		t.Fatalf("the card reads %q", got)
	}
	s.click("notify-allow")
	if s.notifyAskOpen() || s.notifyAsk.label.HasClass("shown") || len(s.notifying.asks) != 0 {
		t.Fatal("after Allow, the card, the label or the question stays")
	}
	if rule := s.config.NotifyRule(origin); rule != config.NotifyAllowed {
		t.Fatalf("the site's rule is %v", rule)
	}
}

func TestTheSettingsListTheSitesAnsweredAndForgetThem(t *testing.T) {
	s := show(t)
	s.answerNotifications("https://mail.example", config.NotifyAllowed)
	s.answerNotifications("https://ads.example", config.NotifyBlocked)
	s.Open(configPage)
	s.frame()
	list := s.node("set-notifications").Text()
	if !strings.Contains(list, "https://mail.exampleAllowed") || !strings.Contains(list, "https://ads.exampleBlocked") {
		t.Fatalf("the settings list %q", list)
	}
	s.click("forget-notify-0")
	if rule := s.config.NotifyRule("https://mail.example"); rule != config.NotifyAsk {
		t.Fatalf("after Forget the site's rule is %v", rule)
	}
	if after := s.node("set-notifications").Text(); strings.Contains(after, "mail.example") {
		t.Fatalf("after Forget the settings list %q", after)
	}
}

func TestAFramesPageAsksNobodyAndWaitsAsDefault(t *testing.T) {
	notes := frameNotifications()
	notes.Ask()
	if got := notes.Permission(); got != "default" {
		t.Fatalf("a frame's page reads %q", got)
	}
}
