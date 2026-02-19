package convert

import (
	"fmt"

	"github.com/aaronjacobs/o11y-migrator/internal/model"
)

// GridWidth is the total grid units (Perses uses 24).
const GridWidth = 24

// DefaultPanelWidths maps panel plugin types to default widths.
var DefaultPanelWidths = map[string]int{
	"StatChart":       6,  // quarter
	"GaugeChart":      6,  // quarter
	"TimeSeriesChart": 12, // half
	"PieChart":        12, // half
	"TimeSeriesTable": 12, // half
}

// DefaultPanelHeight is the default height in grid units.
const DefaultPanelHeight = 8

// ArrangePanels takes a list of panels and produces grid items referencing them
// by index. Fills rows left-to-right, wrapping to next row when full.
func ArrangePanels(panels []model.PersesPanel) []model.PersesGridItem {
	items := make([]model.PersesGridItem, 0, len(panels))
	x, y := 0, 0

	for i, panel := range panels {
		width := DefaultPanelWidths[panel.Spec.Plugin.Kind]
		if width == 0 {
			width = 12 // default to half
		}

		// If single panel, make it full width
		if len(panels) == 1 {
			width = GridWidth
		}

		// Wrap to next row if current panel doesn't fit
		if x+width > GridWidth {
			x = 0
			y += DefaultPanelHeight
		}

		items = append(items, model.PersesGridItem{
			Content: model.PersesRef{Ref: fmt.Sprintf("#/spec/panels/%d", i)},
			Height:  DefaultPanelHeight,
			Width:   width,
			X:       x,
			Y:       y,
		})

		x += width
	}

	return items
}

// BuildLayout creates a single Grid layout from panels.
func BuildLayout(title string, panels []model.PersesPanel) model.PersesLayout {
	return model.PersesLayout{
		Kind: "Grid",
		Spec: model.PersesGridSpec{
			Display: model.PersesGridDisplay{
				Collapse: model.PersesCollapse{Open: true},
				Title:    title,
			},
			Items: ArrangePanels(panels),
		},
	}
}
