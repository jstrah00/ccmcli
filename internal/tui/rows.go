package tui

import "github.com/jstrah00/ccmcli/internal/entries"

const (
	rowHeader  = -1
	rowSpacer  = -2
	rowSection = -3
)

const (
	activeTitle = "Active"
	heldTitle   = "On hold"
)

// row es una línea de la lista: un encabezado de sección (rowSection) o de
// sesión (rowHeader), ambos con count entradas, un espacio entre grupos
// (rowSpacer) o una entrada (entry = índice en la lista mostrada). odd marca
// las entradas pares dentro de su grupo, que van con fondo alternado.
type row struct {
	header string
	count  int
	entry  int
	odd    bool
}

func (m Model) rows() []row { return buildRows(m.shown, m.hasHeld()) }

// hasHeld mira la lista completa para que las secciones no aparezcan y
// desaparezcan al filtrar.
func (m Model) hasHeld() bool {
	for _, e := range m.list {
		if e.Held {
			return true
		}
	}
	return false
}

// buildRows emite un encabezado cada vez que cambia la sesión respecto de la
// fila anterior; una sesión se repite si sus entradas no son contiguas. Con
// sections, también uno de sección al cambiar de Active a On hold (y la
// sesión vuelve a encabezarse).
func buildRows(es []entries.Entry, sections bool) []row {
	var rows []row
	s, h := -1, -1
	for i, e := range es {
		newSection := sections && (i == 0 || e.Held != es[i-1].Held)
		if newSection || i == 0 || e.Pane.Session != es[i-1].Pane.Session {
			if i > 0 {
				rows = append(rows, row{entry: rowSpacer})
			}
			if newSection {
				title := activeTitle
				if e.Held {
					title = heldTitle
				}
				rows = append(rows, row{header: title, entry: rowSection})
				s = len(rows) - 1
			}
			rows = append(rows, row{header: e.Pane.Session, entry: rowHeader})
			h = len(rows) - 1
		}
		rows[h].count++
		if s >= 0 {
			rows[s].count++
		}
		rows = append(rows, row{entry: i, odd: rows[h].count%2 == 0})
	}
	return rows
}
