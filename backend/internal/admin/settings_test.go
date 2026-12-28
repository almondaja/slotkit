package admin

import (
	"encoding/json"
	"testing"
)

func TestNormalizeSettingsValid(t *testing.T) {
	req := map[string]json.RawMessage{
		"business_name":      json.RawMessage(`"Studio Nada"`),
		"tagline":            json.RawMessage(`"Sewa Studio per Jam"`),
		"resource_label":     json.RawMessage(`"Studio"`),
		"logo_url":           json.RawMessage(`""`),
		"theme_color":        json.RawMessage(`"#7c5cff"`),
		"default_dp_percent": json.RawMessage(`"40"`),
		"open_hour":          json.RawMessage(`8`),
		"close_hour":         json.RawMessage(`23`),
		"hold_minutes":       json.RawMessage(`15`),
	}
	out, err := normalizeSettings(req)
	if err != nil {
		t.Fatalf("normalizeSettings: %v", err)
	}
	if string(out["default_dp_percent"]) != "40" {
		t.Fatalf("dp = %s", out["default_dp_percent"])
	}
	if string(out["business_name"]) != `"Studio Nada"` {
		t.Fatalf("business_name = %s", out["business_name"])
	}
	if string(out["tagline"]) != `"Sewa Studio per Jam"` {
		t.Fatalf("tagline = %s", out["tagline"])
	}
	if string(out["resource_label"]) != `"Studio"` {
		t.Fatalf("resource_label = %s", out["resource_label"])
	}
	if string(out["open_hour"]) != "8" {
		t.Fatalf("open_hour = %s", out["open_hour"])
	}
}

func TestNormalizeSettingsInvalid(t *testing.T) {
	kasus := []struct {
		nama string
		req  map[string]json.RawMessage
	}{
		{"key asing", map[string]json.RawMessage{"foo": json.RawMessage(`1`)}},
		{"dp nol", map[string]json.RawMessage{"default_dp_percent": json.RawMessage(`0`)}},
		{"dp tinggi", map[string]json.RawMessage{"default_dp_percent": json.RawMessage(`101`)}},
		{"dp bukan angka", map[string]json.RawMessage{"default_dp_percent": json.RawMessage(`"abc"`)}},
		{"open hour", map[string]json.RawMessage{"open_hour": json.RawMessage(`24`)}},
		{"close hour", map[string]json.RawMessage{"close_hour": json.RawMessage(`0`)}},
		{"hold nol", map[string]json.RawMessage{"hold_minutes": json.RawMessage(`0`)}},
		{"nama bukan string", map[string]json.RawMessage{"business_name": json.RawMessage(`123`)}},
		{"tagline bukan string", map[string]json.RawMessage{"tagline": json.RawMessage(`true`)}},
		{"resource_label bukan string", map[string]json.RawMessage{"resource_label": json.RawMessage(`5`)}},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			if _, err := normalizeSettings(k.req); err == nil {
				t.Fatalf("harus error: %v", k.req)
			}
		})
	}
}
