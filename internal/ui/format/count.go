package format

import "fmt"

// Count formats a quantity with its singular or plural label, as in "1 core" or "4 cores".
func Count(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}
