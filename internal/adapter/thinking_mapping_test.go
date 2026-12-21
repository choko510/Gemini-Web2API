package adapter

import (
	"testing"

	"github.com/Mag1cFall/Gemini-Web2API/internal/config"
	"github.com/Mag1cFall/Gemini-Web2API/internal/gemini"
)

func TestTakeModelSuffixFromModelMapping(t *testing.T) {
	config.SetModelMapping(map[string]string{
		"my-think": "gemini-helium(high)",
		"my-none":  "gemini-helium(none)",
		"my-plain": "gemini-helium",
	})
	t.Cleanup(func() { config.SetModelMapping(map[string]string{}) })

	// 1. エイリアス指定時に MODEL_MAPPING の思考サフィックスが適用される
	model := "my-think"
	suffix, err := takeModelSuffix(&model)
	if err != nil {
		t.Fatalf("takeModelSuffix(my-think) error: %v", err)
	}
	if model != "my-think" {
		t.Fatalf("model mutated to %q, want %q", model, "my-think")
	}
	level, includeThoughts := suffix.apply(gemini.ThinkingLow, true)
	if level != gemini.ThinkingHigh || !includeThoughts {
		t.Fatalf("apply() = (%v, %v), want (%v, true)", level, includeThoughts, gemini.ThinkingHigh)
	}

	// 2. none サフィックス付きエイリアスでは思考出力が抑制される
	model = "my-none"
	suffix, err = takeModelSuffix(&model)
	if err != nil {
		t.Fatalf("takeModelSuffix(my-none) error: %v", err)
	}
	level, includeThoughts = suffix.apply(gemini.ThinkingHigh, true)
	if level != gemini.ThinkingLow || includeThoughts {
		t.Fatalf("apply() = (%v, %v), want (%v, false)", level, includeThoughts, gemini.ThinkingLow)
	}

	// 3. リクエスト側の明示サフィックスは MODEL_MAPPING より優先される
	model = "my-think(low)"
	suffix, err = takeModelSuffix(&model)
	if err != nil {
		t.Fatalf("takeModelSuffix(my-think(low)) error: %v", err)
	}
	if model != "my-think" {
		t.Fatalf("model = %q, want %q", model, "my-think")
	}
	level, _ = suffix.apply(gemini.ThinkingHigh, true)
	if level != gemini.ThinkingLow {
		t.Fatalf("level = %v, want %v", level, gemini.ThinkingLow)
	}

	// 4. サフィックスなしのエイリアスは既存どおり level=0
	model = "my-plain"
	suffix, err = takeModelSuffix(&model)
	if err != nil {
		t.Fatalf("takeModelSuffix(my-plain) error: %v", err)
	}
	if suffix.level != 0 {
		t.Fatalf("suffix.level = %v, want 0", suffix.level)
	}
}
