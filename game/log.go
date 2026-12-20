package game

const LogLines = 5 // líneas visibles en el registro

// AddLog añade una línea al registro (guarda solo las últimas 50)
func (r *Race) AddLog(s string) {
	r.Log = append(r.Log, s)
	if len(r.Log) > 50 {
		r.Log = r.Log[len(r.Log)-50:]
	}
}

// moveTag: nombre del movimiento con el color de su categoría
func moveTag(m *Move) string {
	return categoryColor(m.Category) + m.Name + Reset
}
