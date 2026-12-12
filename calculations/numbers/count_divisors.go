package numbers

// Erwartet eine Zahl n >= 1 und liefert die Anzahl der Teiler dieser Zahl zurück.
func CountDivisors(n int) int {
	// TODO
	if n < 1 {
		return 0
	}
	i := 1
	result := 0
	for range 10 {
		if n%i == 0 {
			result += 1
		}
		i += 1
	}
	return result
}
