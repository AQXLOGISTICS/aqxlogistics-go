package aqxlogistics

import (
	"strings"
	"testing"
)

func TestBuildTrackingLinks(t *testing.T) {
	res := BuildTrackingLinks(" hf-d86b78ab ")
	if res.Waybill != "HF-D86B78AB" {
		t.Fatalf("unexpected waybill: %s", res.Waybill)
	}
	if !strings.Contains(res.AQXTrackingURL, "HF-D86B78AB") {
		t.Fatalf("unexpected AQX URL: %s", res.AQXTrackingURL)
	}
	if !strings.Contains(res.SeventeenTrackURL, "fc=10154") {
		t.Fatalf("missing 17TRACK carrier #10154: %s", res.SeventeenTrackURL)
	}
}

func TestNewClientDefaults(t *testing.T) {
	c := NewClient()
	if c.BaseURL != DefaultBaseURL {
		t.Fatalf("expected %s, got %s", DefaultBaseURL, c.BaseURL)
	}
}
