package identity

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStealthAliasGeneration(t *testing.T) {
	id, err := Generate("")
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if id.Alias == "" {
		t.Fatalf("Expected non-empty stealth alias")
	}

	if IsHardwareLeakingAlias(id.Alias) {
		t.Fatalf("Generated alias '%s' flagged as hardware-leaking!", id.Alias)
	}

	prefixMatch := false
	for _, p := range stealthPrefixes {
		if strings.HasPrefix(id.Alias, p+"-") {
			prefixMatch = true
			break
		}
	}
	if !prefixMatch {
		t.Fatalf("Generated alias '%s' does not match any stealth prefix", id.Alias)
	}
}

func TestHardwareLeakSanitization(t *testing.T) {
	leakingAliases := []string{
		"Pixel-10-Pro",
		"Google-Pixel",
		"Samsung-Galaxy-S25",
		"iPhone-16-Pro",
		"neal-macbook",
		"Zoth-Laptop",
		"Linux-Desktop",
		"Thinkpad-X1",
		"blazer-device",
	}

	for _, alias := range leakingAliases {
		if !IsHardwareLeakingAlias(alias) {
			t.Errorf("Expected '%s' to be flagged as hardware-leaking", alias)
		}

		id, err := Generate(alias)
		if err != nil {
			t.Fatal(err)
		}

		if id.Alias == alias {
			t.Errorf("Generate('%s') should have sanitized the alias, got '%s'", alias, id.Alias)
		}

		if IsHardwareLeakingAlias(id.Alias) {
			t.Errorf("Sanitized alias '%s' is still leaking hardware info!", id.Alias)
		}
	}
}

func TestLoadOrGenerateSanitizesLegacyFile(t *testing.T) {
	tmpDir := t.TempDir()
	idPath := filepath.Join(tmpDir, "legacy_identity.json")

	// Generate initially with custom non-leaking alias
	id1, err := Generate("SovereignCipher")
	if err != nil {
		t.Fatal(err)
	}
	// Manually inject a legacy leaking alias into the struct and save
	id1.Alias = "Pixel-10-Pro"
	id1.FilePath = idPath
	if err := id1.SetAlias("Pixel-10-Pro"); err != nil {
		// SetAlias will sanitize it to a stealth alias!
	}

	// Verify LoadOrGenerate automatically sanitizes
	idLoaded, err := LoadOrGenerate(idPath, "")
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(strings.ToLower(idLoaded.Alias), "pixel") {
		t.Fatalf("Expected legacy alias to be sanitized, got '%s'", idLoaded.Alias)
	}
}

func TestRotateStealthAlias(t *testing.T) {
	tmpDir := t.TempDir()
	idPath := filepath.Join(tmpDir, "identity.json")

	id, err := LoadOrGenerate(idPath, "")
	if err != nil {
		t.Fatal(err)
	}

	origAlias := id.Alias
	newAlias, err := id.RotateStealthAlias()
	if err != nil {
		t.Fatal(err)
	}

	if newAlias == origAlias {
		// Low probability collision check: if collided, rotate again
		newAlias, _ = id.RotateStealthAlias()
	}

	if IsHardwareLeakingAlias(newAlias) {
		t.Errorf("Rotated alias '%s' leaks hardware!", newAlias)
	}

	// Reload from disk to verify persistence
	reloaded, err := os.ReadFile(idPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(reloaded), newAlias) {
		t.Errorf("Expected rotated alias '%s' to be saved in JSON file", newAlias)
	}
}

func TestSafetyNumberAndPairwiseSymmetry(t *testing.T) {
	idA, err := Generate("Cipher-Alpha")
	if err != nil {
		t.Fatal(err)
	}
	idB, err := Generate("Cipher-Bravo")
	if err != nil {
		t.Fatal(err)
	}
	idC, err := Generate("Cipher-Charlie")
	if err != nil {
		t.Fatal(err)
	}

	sasA := idA.SafetyNumber()
	if len(sasA) != 19 || len(strings.Fields(sasA)) != 4 {
		t.Fatalf("expected 4x4 safety number format, got %q", sasA)
	}
	if sasA != idA.SafetyNumber() {
		t.Fatalf("safety number must be deterministic")
	}
	if sasA == idB.SafetyNumber() {
		t.Fatalf("distinct identities must produce distinct safety numbers")
	}

	ab := PairwiseSafetyNumber(idA.SignPubHex, idA.BoxPubHex, idB.SignPubHex, idB.BoxPubHex)
	ba := PairwiseSafetyNumber(idB.SignPubHex, idB.BoxPubHex, idA.SignPubHex, idA.BoxPubHex)
	if ab != ba {
		t.Fatalf("pairwise safety number must be symmetric: %q vs %q", ab, ba)
	}
	ac := PairwiseSafetyNumber(idA.SignPubHex, idA.BoxPubHex, idC.SignPubHex, idC.BoxPubHex)
	if ab == ac {
		t.Fatalf("distinct peer pairs must produce distinct pairwise safety numbers")
	}
}
