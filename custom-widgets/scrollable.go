package customwidgets

import (
	ui "github.com/gizak/termui/v3"
)

// A interface for widget that have scrolls methods and set border style from custom widgets.
type Scrollable interface {
	SetBorderStyle(ui.Style)
	ScrollDown()
	ScrollUp()
}
