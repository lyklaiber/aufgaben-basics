package count

// Erwartet eine Liste von Strings sowie einen String, der gezählt werden soll.
// Liefer die Anzahl der Vorkommen des gesuchten Strings in der Liste.
func Count(strings []string, search string) int {
	i := 0
	count := 0
	for range len(strings) {
		if strings[i] == search {
			count++
		}
		i++
	}
	return count
}
