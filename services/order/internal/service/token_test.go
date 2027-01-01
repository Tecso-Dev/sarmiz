package service

import "testing"

func TestHashOrderToken(t *testing.T) {
	t.Parallel()

	// SHA-256 of "abc".
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if got := hashOrderToken("abc"); got != want {
		t.Fatalf("hashOrderToken(abc) = %q, want %q", got, want)
	}
}

func TestOrderTokenMatches(t *testing.T) {
	t.Parallel()

	stored := hashOrderToken("correct-token")

	tests := []struct {
		name       string
		raw        string
		storedHash string
		want       bool
	}{
		{"matching token", "correct-token", stored, true},
		{"wrong token", "wrong-token", stored, false},
		{"empty token", "", stored, false},
		{"missing stored hash", "correct-token", "", false},
		{"malformed stored hash", "correct-token", "not-a-sha256-hash", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := orderTokenMatches(tt.raw, tt.storedHash); got != tt.want {
				t.Fatalf("orderTokenMatches() = %v, want %v", got, tt.want)
			}
		})
	}
}
