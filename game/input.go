package game

import (
	"fmt"
	"os"

	"golang.org/x/term"
)

type Key int

const (
	KeyNone Key = iota
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeyEnter
)

// ReadKey espera UNA tecla. El modo raw se activa solo durante la lectura,
// así el resto del tiempo la terminal se comporta normal.
func ReadKey() Key {
	fd := int(os.Stdin.Fd())
	old, err := term.MakeRaw(fd)
	if err != nil {
		fmt.Print(ShowCursor + AltScreenOff)
		fmt.Println("Necesitas ejecutar el juego en una terminal real.")
		os.Exit(1)
	}

	buf := make([]byte, 8)
	n, _ := os.Stdin.Read(buf)
	term.Restore(fd, old)

	if n == 0 {
		return KeyNone
	}
	switch {
	case buf[0] == 3: // Ctrl+C: salimos limpiando la pantalla
		fmt.Print(ShowCursor + AltScreenOff)
		os.Exit(0)
	case buf[0] == 13 || buf[0] == 10:
		return KeyEnter
	case buf[0] == 27 && n >= 3 && (buf[1] == '[' || buf[1] == 'O'):
		switch buf[2] {
		case 'A':
			return KeyUp
		case 'B':
			return KeyDown
		case 'C':
			return KeyRight
		case 'D':
			return KeyLeft
		}
	}
	return KeyNone
}
