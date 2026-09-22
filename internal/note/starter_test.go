package note

import "testing"

// TestStarterCompiles даёт зелёную стартовую проверку. Полные tests ниже
// намеренно красные, пока TODO не реализованы.
func TestStarterCompiles(t *testing.T) {
	var _ Repository
	_ = NewUseCase
}
