package rectangles

import (
	"fmt"
)

// Erwartet zwei Seitenlängen `height` und `width`.
// Zeichnet ein Rechteck mit diesen Seitenlängen auf der Konsole.
// Die Zeichen für Rand und Füllung des Rechtecks werden als Parameter erwartet.
func DrawRectangle(height, width int, inner, outer string) {
	w := ""
	b := ""
	for range width {
		w = w + outer
	}
	if width > 2 {
		b = outer
		for range width - 2 {
			b = b + inner
		}
		b = b + outer
	} else if width == 2 {
		b = outer + outer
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
// - Wenn Sie diese Aufgabe gelöst haben, können Sie die Aufgaben
//   für das Zeichnen von leeren und gefüllten Rechtecken sehr viel einfacher lösen.
