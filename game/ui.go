package game

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ---------------------------- ANSI ----------------------------

const (
	ClearScreen  = "\033[H\033[2J"
	HideCursor   = "\033[?25l"
	ShowCursor   = "\033[?25h"
	Reset        = "\033[0m"
	Red          = "\033[31m"
	Green        = "\033[32m"
	Yellow       = "\033[33m"
	Blue         = "\033[34m"
	Magenta      = "\033[35m"
	Cyan         = "\033[36m"
	Gray         = "\033[90m"
	CursorHome   = "\033[H"
	ClearToEnd   = "\033[J"
	ClearLineEnd = "\033[K"
	AltScreenOn  = "\033[?1049h"
	AltScreenOff = "\033[?1049l"
)

// ---------------------------- MEDIDAS ----------------------------

const (
	ColsPerMeter = 2

	// Anchos EXTERIORES de las tres columnas (incluyen el borde de su caja)
	LeftW    = 14
	CenterW  = 46
	RightW   = 22
	BodyW    = LeftW + 1 + CenterW + 1 + RightW // 84
	BodyRows = 15

	TrackW   = CenterW - 2 // ancho interior de la pista
	CarW     = 12          // ancho del dibujo de un coche
	CardW    = 20          // ancho exterior de una tarjeta de movimiento
	CardRows = 6

	FrameColor = Gray
)

// Scene: lo que cambia entre un fotograma y el siguiente
type Scene struct {
	Banner  string
	Status  string
	PlayerX int
	RivalX  int
	Offset  int
	Next    *Section   // sección del panel derecho (nil = meta)
	Cards   []MoveCard // movimientos que se muestran abajo
}

type laneEntry struct {
	state *CarState
	x     int
	color string
}

// ---------------------------- UTILIDADES DE TEXTO ----------------------------

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

// visibleLen cuenta solo lo que se ve (ignora los códigos de color)
func visibleLen(s string) int {
	return utf8.RuneCountInString(ansiRe.ReplaceAllString(s, ""))
}

func padRight(s string, w int) string {
	if n := visibleLen(s); n < w {
		return s + strings.Repeat(" ", w-n)
	}
	return s
}

func padLeft(s string, w int) string {
	if n := visibleLen(s); n < w {
		return strings.Repeat(" ", w-n) + s
	}
	return s
}

func center(s string, w int) string {
	n := visibleLen(s)
	if n >= w {
		return s
	}
	left := (w - n) / 2
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", w-n-left)
}

// fit recorta un texto SIN colores a w caracteres
func fit(s string, w int) string {
	r := []rune(s)
	if len(r) > w {
		return string(r[:w])
	}
	return s
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// centerBlock centra un dibujo como bloque (todas las líneas al mismo ancho)
func centerBlock(art []string, w int) []string {
	width := 0
	for _, l := range art {
		if n := utf8.RuneCountInString(l); n > width {
			width = n
		}
	}
	if width > w {
		width = w
	}
	out := make([]string, len(art))
	for i, l := range art {
		out[i] = center(padRight(fit(l, width), width), w)
	}
	return out
}

// padRows centra un dibujo en vertical rellenando con líneas vacías hasta h
func padRows(art []string, h int) []string {
	if len(art) >= h {
		return art[:h]
	}
	top := (h - len(art)) / 2
	out := make([]string, 0, h)
	for i := 0; i < top; i++ {
		out = append(out, "")
	}
	out = append(out, art...)
	for len(out) < h {
		out = append(out, "")
	}
	return out
}

func laneText(l Lane) string {
	if l == Left {
		return "Izq"
	}
	return "Der"
}

func PhaseName(p Phase) string {
	switch p {
	case Positioning:
		return "Posicionamiento"
	case Entry:
		return "Entrada"
	case Apex:
		return "Curva"
	case Exit:
		return "Salida"
	}
	return "?"
}

// ---------------------------- CAJAS ----------------------------

// hr es una fila especial: una línea horizontal dentro de una caja
func hr(c byte) string { return "\x00" + string(c) }

// frame dibuja una caja redondeada alrededor de las filas. w = ancho interior.
func frame(rows []string, w int, topLabel, color string) []string {
	dashes := strings.Repeat("-", w)
	if topLabel != "" {
		tag := "-[" + topLabel + "]"
		n := w - utf8.RuneCountInString(tag)
		if n < 0 {
			n = 0
		}
		dashes = tag + strings.Repeat("-", n)
	}

	out := make([]string, 0, len(rows)+2)
	out = append(out, color+"."+dashes+"."+Reset)
	for _, row := range rows {
		if strings.HasPrefix(row, "\x00") {
			out = append(out, color+"|"+strings.Repeat(row[1:], w)+"|"+Reset)
			continue
		}
		out = append(out, color+"|"+Reset+padRight(row, w)+color+"|"+Reset)
	}
	out = append(out, color+"'"+strings.Repeat("-", w)+"'"+Reset)
	return out
}

// logBox: las últimas LogLines líneas del combate
func (r *Race) logBox() []string {
	rows := make([]string, LogLines)
	start := len(r.Log) - LogLines
	for i := range rows {
		if idx := start + i; idx >= 0 {
			rows[i] = " " + r.Log[idx]
		}
	}
	return frame(rows, BodyW-2, "REGISTRO", FrameColor)
}

// ---------------------------- NOMBRES Y COLORES ----------------------------

func categoryName(c BattleCategory) string {
	switch c {
	case Offensive:
		return "Ofensivo"
	case Defensive:
		return "Defensivo"
	case Technical:
		return "Técnico"
	}
	return "?"
}

func categoryColor(c BattleCategory) string {
	switch c {
	case Offensive:
		return Red
	case Defensive:
		return Blue
	case Technical:
		return Magenta
	}
	return Reset
}

func featureName(f SectionFeature) string {
	switch f {
	case Gutter:
		return "Gutter"
	case Banking:
		return "Banking"
	case Bumps:
		return "Baches"
	case Hairpin:
		return "Horquilla"
	case Blind:
		return "Ciega"
	case Guardrail:
		return "Guardrail"
	}
	return "?"
}

func featuresText(s *Section) string {
	if len(s.Features) == 0 {
		return "ninguno"
	}
	names := make([]string, len(s.Features))
	for i, f := range s.Features {
		names[i] = featureName(f)
	}
	return strings.Join(names, ", ")
}

func directionText(d Direction) string {
	switch d {
	case DirLeft:
		return "Izquierda <--"
	case DirRight:
		return "Derecha -->"
	}
	return "Recta ==="
}

func (r *Race) leaderText() string {
	switch {
	case r.Gap < 0:
		return "vas líder"
	case r.Gap > 0:
		return "vas detrás"
	}
	return "lado a lado"
}

func barColor(ratio float64) string {
	if ratio < 0.25 {
		return Red
	}
	if ratio < 0.5 {
		return Yellow
	}
	return Green
}

func lights(lit int) string {
	var sb strings.Builder
	for i := 0; i < 3; i++ {
		if i < lit {
			sb.WriteString(Red + "(O) " + Reset)
		} else {
			sb.WriteString(Gray + "( ) " + Reset)
		}
	}
	return sb.String()
}

func goLights() string { return Green + "(O) (O) (O)  ¡GO!" + Reset }

// ---------------------------- COLUMNA IZQUIERDA: clima + barras ----------------------------

func weatherArt(w Weather) ([]string, string) {
	switch w {
	case Rainy:
		return []string{` .--. `, `(____)`, `/ / / `}, "Lluvioso"
	case Windy:
		return []string{` ~~~~~>`, `~~~~~~>`, ` ~~~>  `}, "Ventoso"
	case Foggy:
		return []string{`~ ~ ~ ~ ~`, ` ~ ~ ~ ~ `, `~ ~ ~ ~ ~`}, "Niebla"
	}
	return []string{` \  |  / `, `-- ( ) --`, ` /  |  \ `}, "Soleado"
}

// vbarRows: filas interiores de una barra vertical (de arriba a abajo)
func vbarRows(cur, max float64, rows int) []string {
	ratio := 0.0
	if max > 0 {
		ratio = cur / max
	}
	filled := int(ratio*float64(rows) + 0.5)
	color := barColor(ratio)

	out := make([]string, rows)
	for i := 0; i < rows; i++ {
		if rows-i <= filled {
			out[i] = color + "##" + Reset
		} else {
			out[i] = "  "
		}
	}
	return out
}

func (r *Race) leftColumn() []string {
	// Caja del clima
	art, name := weatherArt(r.Weather)
	lines := centerBlock(art, LeftW-2)
	for i := range lines {
		lines[i] = Yellow + lines[i] + Reset
	}
	lines = append(lines, hr('-'),
		center(Yellow+fmt.Sprintf("%s (%d)", name, r.WeatherLeft)+Reset, LeftW-2))
	out := frame(lines, LeftW-2, "", FrameColor)

	// Barras verticales del jugador: T = neumáticos, B = frenos
	p := r.Player
	tires := frame(vbarRows(p.Resources.Tires, p.Car.MaxResources.Tires, 4), 2, "", FrameColor)
	brakes := frame(vbarRows(p.Resources.Brakes, p.Car.MaxResources.Brakes, 4), 2, "", FrameColor)
	for i := range tires {
		out = append(out, "  "+tires[i]+"  "+brakes[i]+"  ")
	}
	out = append(out, "   T     B    ")
	return out
}

// ---------------------------- COLUMNA CENTRAL: pista ----------------------------

func roadLine(offset, width int) string {
	var sb strings.Builder
	for i := 0; i < width; i++ {
		if (i+offset)%4 < 2 {
			sb.WriteByte('-')
		} else {
			sb.WriteByte(' ')
		}
	}
	return sb.String()
}

func carInfo(s *CarState, isPlayer bool) [4]string {
	name := s.Car.Name
	if isPlayer {
		name += " (Tú)"
	}
	return [4]string{
		name,
		categoryName(s.Car.Style),
		"Carril: " + laneText(s.Lane),
		fmt.Sprintf("N:%.0f F:%.0f", s.Resources.Tires, s.Resources.Brakes),
	}
}

// infoRows: datos del jugador (izq), gap (centro) y rival (der)
func (r *Race) infoRows() []string {
	const side = 15
	midW := TrackW - 2*side

	p, q := carInfo(r.Player, true), carInfo(r.Rival, false)
	pc := [4]string{Cyan, categoryColor(r.Player.Car.Style), Yellow, Gray}
	qc := [4]string{Red, categoryColor(r.Rival.Car.Style), Yellow, Gray}

	gapColor := Yellow
	if r.Gap < 0 {
		gapColor = Green
	} else if r.Gap > 0 {
		gapColor = Red
	}
	gapTxt, lead := fmt.Sprintf("Gap %+.1f m", r.Gap), r.leaderText()
	if r.playerBlinded() {
		gapTxt, lead, gapColor = "Gap ???", "sin visión", Gray
		q[2] = "Carril: ???"
	}
	mid := [4]string{"", gapColor + gapTxt + Reset, gapColor + "(" + lead + ")" + Reset, ""}

	rows := make([]string, 4)
	for i := range rows {
		left := pc[i] + fit(p[i], side) + Reset
		right := qc[i] + fit(q[i], side) + Reset
		rows[i] = padRight(left, side) + center(mid[i], midW) + padLeft(right, side)
	}
	return rows
}

func (r *Race) centerBox(sc Scene) []string {
	var lanes [2]laneEntry
	pRow, rRow := r.Player.Lane, r.Rival.Lane
	if pRow == rRow { // mismo carril: el de atrás se dibuja en la otra fila (solo visual)
		if r.Gap > 0 {
			pRow = 1 - pRow
		} else {
			rRow = 1 - rRow
		}
	}
	lanes[pRow] = laneEntry{r.Player, sc.PlayerX, Cyan}
	lanes[rRow] = laneEntry{r.Rival, sc.RivalX, Red}

	rows := []string{center(sc.Banner, TrackW)}
	for i, e := range lanes {
		x := clampInt(e.x, 0, TrackW-CarW) // el coche nunca se sale de la caja
		art := e.state.Car.Art
		if r.playerBlinded() && e.state == r.Rival { // el rival se esconde
			art = make([]string, len(e.state.Car.Art))
			art[len(art)/2] = "    ???"
		}
		for _, line := range art {
			rows = append(rows, strings.Repeat(" ", x)+e.color+line+Reset)
		}
		if i == 0 {
			rows = append(rows, Gray+roadLine(sc.Offset, TrackW)+Reset)
		}
	}
	rows = append(rows, hr('='))
	rows = append(rows, r.infoRows()...)
	return frame(rows, TrackW, "", FrameColor)
}

// ---------------------------- COLUMNA DERECHA: próxima sección ----------------------------

func (r *Race) rightColumn(next *Section, status string) []string {
	const artRows = 6
	w := RightW - 2

	fog := r.rule().HideWith // nil si no hay niebla
	hidden := false

	var art []string
	var label string
	if next == nil { // última sección: se muestra la meta en la que estás
		cur := r.Track[r.Current]
		art, label = cur.Art, cur.Name
	} else {
		art, label = next.Art, next.Name
		if fog != nil {
			art, label, hidden = fog.Art, fog.Name, true
		} else if next.Has(Blind) {
			hidden = true
		}
	}

	rows := centerBlock(padRows(art, artRows), w)
	rows = append(rows, hr('-'), center(Yellow+fit(label, w)+Reset, w))
	out := frame(rows, w, "PRÓXIMA", FrameColor)

	info := []string{"", "", "", "Fase: " + status}
	if next != nil {
		info[0] = "Dir: " + directionText(next.Dir)
		info[1] = fmt.Sprintf("Largo: %.0f m", next.Length)
		info[2] = "Rasgos: " + featuresText(next)
		if hidden {
			info[0], info[2] = "Dir: ???", "Rasgos: ???"
		}
		if fog != nil {
			info[1] = "Largo: ???"
		}
	} else {
		info[0] = "Fin de carrera"
	}
	for _, s := range info {
		out = append(out, " "+fit(s, RightW-1))
	}
	return out
}

// ---------------------------- TARJETAS DE MOVIMIENTOS ----------------------------

// delta muestra el efecto en el recurso: gastar = negativo, recuperar = positivo
func delta(cost float64) string {
	if cost == 0 {
		return Gray + fmt.Sprintf("%4s", "0") + Reset
	}
	txt := fmt.Sprintf("%4s", fmt.Sprintf("%+.0f", -cost))
	if cost > 0 {
		return Red + txt + Reset
	}
	return Green + txt + Reset
}

func cardRows(c MoveCard) ([]string, string) {
	inner := CardW - 2
	var rows []string
	var color string

	if c.Move == nil { // card genérica
		color = Cyan
		if c.Selected {
			color = Yellow
		}
		rows = []string{center(color+fit(c.Title, inner)+Reset, inner)}
		for _, l := range c.Lines {
			rows = append(rows, center(fit(l, inner), inner))
		}
	} else {
		m := c.Move
		color = categoryColor(m.Category)
		nameColor := Reset

		var last string
		if c.Locked {
			color, nameColor = Gray, Gray
			last = Gray + fit(c.Reason, inner) + Reset
		} else {
			last = color + fmt.Sprintf("%s %.1fm", strings.ToUpper(categoryName(m.Category)), m.Distance) + Reset
		}
		if c.Selected {
			color, nameColor = Yellow, Yellow
		}
		rows = []string{
			center(nameColor+fit(m.Name, inner)+Reset, inner),
			center("Brakes: "+delta(c.Cost.Brakes), inner),
			center("Tires:  "+delta(c.Cost.Tires), inner),
			center(last, inner),
		}
	}

	for len(rows) < 4 { // todas las cards miden lo mismo
		rows = append(rows, "")
	}
	return rows, color
}

func cardsBlock(cards []MoveCard) []string {
	const slots = 4
	gap := (BodyW - slots*CardW) / (slots - 1)

	var cols [slots][]string
	for i := 0; i < slots; i++ {
		if i < len(cards) {
			rows, color := cardRows(cards[i])
			cols[i] = frame(rows, CardW-2, strconv.Itoa(i+1), color)
		} else {
			blank := make([]string, CardRows)
			for j := range blank {
				blank[j] = strings.Repeat(" ", CardW)
			}
			cols[i] = blank
		}
	}

	out := make([]string, CardRows)
	for line := 0; line < CardRows; line++ {
		parts := make([]string, slots)
		for i := 0; i < slots; i++ {
			parts[i] = cols[i][line]
		}
		out[line] = strings.Join(parts, strings.Repeat(" ", gap))
	}
	return out
}

// ---------------------------- RENDER ----------------------------

func rowAt(col []string, i, w int) string {
	if i < len(col) {
		return padRight(col[i], w)
	}
	return strings.Repeat(" ", w)
}

// Render dibuja un fotograma completo
func (r *Race) Render(sc Scene) {
	left := r.leftColumn()
	mid := r.centerBox(sc)
	right := r.rightColumn(sc.Next, sc.Status)

	rows := make([]string, 0, BodyRows+1+CardRows)
	for i := 0; i < BodyRows; i++ {
		rows = append(rows, rowAt(left, i, LeftW)+" "+rowAt(mid, i, CenterW)+" "+rowAt(right, i, RightW))
	}

	// Fila del título: mapa de pista a la izquierda, título en el centro
	rows = append(rows, center(Yellow+"A S C I I   R A C E R"+Reset, BodyW))
	rows = append(rows, cardsBlock(sc.Cards)...)
	rows = append(rows, r.logBox()...) // <-- nueva

	// Marco exterior con 1 espacio de margen a cada lado
	for i := range rows {
		rows[i] = " " + padRight(rows[i], BodyW) + " "
	}
	screen := frame(rows, BodyW+2, "", FrameColor)

	fmt.Print(CursorHome + strings.Join(screen, ClearLineEnd+"\n") + ClearLineEnd + ClearToEnd)
}
