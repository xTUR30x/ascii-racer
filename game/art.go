package game

import "unicode/utf8"

var mirrorChars = map[rune]rune{
	'/': '\\', '\\': '/', '(': ')', ')': '(',
	'<': '>', '>': '<', '[': ']', ']': '[', '{': '}', '}': '{',
}

// MirrorArt devuelve el dibujo reflejado horizontalmente
func MirrorArt(art []string) []string {
	width := 0
	for _, l := range art {
		if n := utf8.RuneCountInString(l); n > width {
			width = n
		}
	}

	out := make([]string, len(art))
	for i, l := range art {
		r := []rune(l)
		for len(r) < width { // todas las líneas al mismo ancho
			r = append(r, ' ')
		}
		for a, b := 0, len(r)-1; a < b; a, b = a+1, b-1 {
			r[a], r[b] = r[b], r[a]
		}
		for j, c := range r {
			if s, ok := mirrorChars[c]; ok {
				r[j] = s
			}
		}
		out[i] = string(r)
	}
	return out
}
