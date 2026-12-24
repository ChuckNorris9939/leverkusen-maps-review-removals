package main

import (
	"strings"
	"testing"
)

func TestUmamiAnalyticsFromConfig(t *testing.T) {
	cfg, err := parseDashboardTOML("[analytics]\nenabled = true\nsrc = \"https://umami.example.test/script.js\"\nwebsite_id = \"test-id\"\nprivacy_text = \"Selbst gehostet.\"\n")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Analytics.WebsiteID != "test-id" {
		t.Fatal("website_id was not parsed")
	}
	a := args{City: "Leverkusen", LegalName: "Test", AnalyticsEnabled: true, AnalyticsSrc: cfg.Analytics.Src, AnalyticsWebsiteID: cfg.Analytics.WebsiteID, AnalyticsPrivacyText: cfg.Analytics.PrivacyText}
	page := makeHTML(a, nil)
	for _, want := range []string{`"websiteId":"test-id"`, "script.dataset.websiteId", "Reichweitenanalyse mit Umami"} {
		if !strings.Contains(page, want) {
			t.Errorf("dashboard missing %q", want)
		}
	}
	if !strings.Contains(datenschutzPage(a), "Umami geladen werden") {
		t.Error("privacy page does not name Umami")
	}
}
