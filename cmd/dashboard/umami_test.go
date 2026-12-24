package main

import (
	"os"
	"path/filepath"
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
	for _, want := range []string{`"websiteId":"test-id"`, "script.dataset.websiteId", "Besucherstatistik mit selbst gehostetem Umami"} {
		if !strings.Contains(page, want) {
			t.Errorf("dashboard missing %q", want)
		}
	}
	if !strings.Contains(datenschutzPage(a), "selbst gehostetes Umami-Skript") {
		t.Error("privacy page does not name Umami")
	}
}

func TestUmamiAndCartoWorkWithoutLegalPages(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	config := "[legal]\nenabled = false\n[analytics]\nenabled = true\nsrc = \"https://umami.example.test/script.js\"\nwebsite_id = \"test-id\"\n[carto]\nenabled = true\nprivacy_text = \"CARTO.\"\n"
	if err := os.WriteFile(path, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	a, err := parseArgs([]string{"--config", path})
	if err != nil {
		t.Fatal(err)
	}
	page := makeHTML(a, nil)
	if !strings.Contains(page, `"websiteId":"test-id"`) || !cartoTilesEnabled(a) {
		t.Fatal("analytics or tiles disabled without legal pages")
	}
	if strings.Contains(page, `href="datenschutz.html"`) {
		t.Fatal("page links to a privacy page that is not built")
	}
}
