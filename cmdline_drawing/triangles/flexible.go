package triangles

import (
	"fmt"
)

// Erwartet eine Seitenlänge `length`.
// Zeichnet ein gleichschenkliges, rechtwinkliges Dreieck mit diesen Seitenlängen auf der Konsole.
// Der rechte Winkel soll links unten liegen und die Seiten sollen
// vertikal bzw. horizontal verlaufen.
// Die Zeichen für Rand und Füllung des Rechtecks werden als Parameter erwartet.
func DrawTriangle(length int, inner, outer string) {
	i := 1
	for range length {
		if i == 1 || i == length {
			for range i {
				fmt.Print(outer)
			}
		} else {
			j := 1
			for range i {
				if j == 1 || j == i {
					fmt.Print(outer)
				} else {
					fmt.Print(inner)
				}
				j++
			}
		}
		i += 1
		fmt.Println("")
	}
}
