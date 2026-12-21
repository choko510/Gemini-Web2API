package config

import "testing"

func TestParseModelMappingWithThinkingSuffix(t *testing.T) {
	mapping, err := ParseModelMapping("fast:gemini-helium(low),think:gemini-helium(high),deep:gemini-4-carbon@think=medium,budget:gemini-4-neon(8192)")
	if err != nil {
		t.Fatalf("ParseModelMapping returned unexpected error: %v", err)
	}
	if got := mapping["think"]; got != "gemini-helium(high)" {
		t.Fatalf("mapping[think] = %q, want %q", got, "gemini-helium(high)")
	}

	SetModelMapping(mapping)
	t.Cleanup(func() { SetModelMapping(map[string]string{}) })

	if got := MapModel("think"); got != "gemini-helium" {
		t.Fatalf("MapModel(think) = %q, want %q", got, "gemini-helium")
	}
	if got := MapModelSuffix("think"); got != "high" {
		t.Fatalf("MapModelSuffix(think) = %q, want %q", got, "high")
	}
	if got := MapModel("models/deep"); got != "gemini-4-carbon" {
		t.Fatalf("MapModel(models/deep) = %q, want %q", got, "gemini-4-carbon")
	}
	if got := MapModelSuffix("models/deep"); got != "medium" {
		t.Fatalf("MapModelSuffix(models/deep) = %q, want %q", got, "medium")
	}
	if got := MapModelSuffix("budget"); got != "8192" {
		t.Fatalf("MapModelSuffix(budget) = %q, want %q", got, "8192")
	}
}

func TestParseModelMappingRejectsInvalidThinkingSuffix(t *testing.T) {
	cases := []string{
		"bad:gemini-helium(invalid)",
		"empty:gemini-helium()",
		"emptyat:gemini-helium@think=",
		"nobase:(high)",
	}
	for _, tc := range cases {
		if _, err := ParseModelMapping(tc); err == nil {
			t.Errorf("ParseModelMapping(%q) expected error, got nil", tc)
		}
	}
}
