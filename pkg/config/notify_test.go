package config_test

import (
	"testing"

	"github.com/lantervale/light/pkg/config"
)

func TestEachSiteHasItsOwnAnswerOnNotifications(t *testing.T) {
	c := config.Default()
	c = c.WithNotifyRule("https://mail.example", config.NotifyAllowed)
	c = c.WithNotifyRule("https://ads.example", config.NotifyBlocked)
	for _, s := range []struct {
		origin string
		want   config.NotifyRule
	}{
		{"https://mail.example", config.NotifyAllowed},
		{"https://ads.example", config.NotifyBlocked},
		{"http://mail.example", config.NotifyAsk},
		{"https://news.example", config.NotifyAsk},
	} {
		if got := c.NotifyRule(s.origin); got != s.want {
			t.Errorf("%s: %v, want %v", s.origin, got, s.want)
		}
	}
	c = c.WithNotifyRule("https://mail.example", config.NotifyBlocked)
	c = c.WithNotifyRule("https://ads.example", config.NotifyAsk)
	if c.NotifyAllowedSites != "" || c.NotifyBlockedSites != "https://mail.example" {
		t.Errorf("after a change, allowed %q and blocked %q", c.NotifyAllowedSites, c.NotifyBlockedSites)
	}
}
