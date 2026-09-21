package password

import "testing"

func TestGenerateCreatesDistinctCopySafePasswords(t *testing.T) {
	first, err := Generate()
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	second, err := Generate()
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if len(first) != generatedPasswordLength {
		t.Fatalf("Generate() length = %d, want %d", len(first), generatedPasswordLength)
	}
	if first == second {
		t.Fatal("Generate() returned the same password twice")
	}
	for _, excluded := range "0OIl1" {
		for _, character := range first {
			if character == excluded {
				t.Fatalf("Generate() included ambiguous character %q", excluded)
			}
		}
	}
}
