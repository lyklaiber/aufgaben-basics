package rectangles

import (
	"fmt"
)

// Erwartet zwei Seitenlängen `height` und `width`.
// Zeichnet ein Rechteck mit diesen Seitenlängen auf der Konsole.
// Der Rand des Rechtecks soll aus `#`-Zeichen bestehen, der Innenraum soll leer sein.
func DrawEmptyRectangle(height, width int) {
	w := ""
	b := ""
	for range width {
		w = w + "#"
	}
	if width > 2 {
		b = "#"
		for range width - 2 {
			b = b + " "
		}
		b = b + "#"
	} else if width == 2 {
		b = "##"
	}
	results := w
	for range height - 2 {
		results = fmt.Sprintf("%s\n%s", results, b)
	}
	if height >= 2 {
		results = fmt.Sprintf("%s\n%s", results, w)
	}
	fmt.Println(results)
}

// REMARKS
// - Diese Aufgabe ist eine etwas komplexere Variante der Aufgabe "Gefülltes Rechteck zeichnen".
//   Man geht dabei ähnlich vor, muss allerdings zusätzlich prüfen, ob man sich am Rand des Rechtecks befindet.
