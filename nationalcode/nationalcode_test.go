package nationalcode

import "testing"

func TestIsValid(t *testing.T) {
	tests := []struct {
		name  string
		code  string
		valid bool
	}{
		// کدهای معتبر
		{"valid_1", "4198923851", true},
		{"valid_2", "7498353962", true},
		{"valid_3", "6251219084", true},

		// کدهای نامعتبر
		{"invalid_repetitive", "1111111111", false},
		{"invalid_checksum", "0013523654", false},
		{"invalid_random", "1234567890", false},
		{"invalid_letters", "abcdefghij", false},
		{"invalid_short", "123456789", false},
		{"invalid_empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValid(tt.code)
			if result != tt.valid {
				t.Errorf("IsValid(%s) = %v, expected %v", tt.code, result, tt.valid)
			}
		})
	}
}

func BenchmarkIsValid(b *testing.B) {
	for i := 0; i < b.N; i++ {
		IsValid("4198923851")
	}
}
