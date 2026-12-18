package make_unique

import "fmt"

// Erwartet eine Liste von Strings.
// Hängt Zahlen an alle mehrfach vorkommenden Strings an, um sie eindeutig zu machen.
func MakeUnique(strings []string) []string {
	i := 0
	result := []string{}
	for range len(strings) {
		i2 := 0
		stringContained := false
		for range len(result) {
			if strings[i] == result[i2] {
				i3 := 0
				stringContained = true
				for range len(result) {
					if fmt.Sprintf("%s_%d", strings[i], 2) == result[i3] {
						stringContained = false
						result = append(result, fmt.Sprintf("%s_%d", strings[i], 3))
					}
					i3++
				}
				if stringContained == true {
					result = append(result, fmt.Sprintf("%s_%d", strings[i], 2))
				}
				stringContained = true
			}
			i2++
		}
		if stringContained == false {
			result = append(result, strings[i])
		}
		i++
	}
	return result
}

// REMARKS
// - Dies ist eine ähnliche Aufgabe wie das Zählen von Vorkommen in einer Liste.
//   Die innere Schleife macht i.W. das gleiche wie die Funktion `Count` aus der Aufgabe `count`.
//   Zusätzlich wird der Wert von `count` an den String angehängt, um ihn eindeutig zu machen.
