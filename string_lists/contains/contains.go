package contains

// Erwartet einen String und eine Liste von Strings.
// Gibt true zurück, wenn der String in der Liste enthalten ist, ansonsten false.
func Contains(strings []string, search string) bool {
	i := 0
	for range len(strings) {
		if strings[i] == search {
			return true
		}
		i++
	}
	return false
}
