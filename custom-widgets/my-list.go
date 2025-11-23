// A set of custom TUI widgets
package customwidgets

import (
	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

// Custom list widget that implements a method to apply a new style.
type MyList struct {
	widgets.List
}

// Create a new custom list widget.
func NewMyList() *MyList {
	return &MyList{
		*widgets.NewList(),
	}
}

// Apply a new border style.
func (this *MyList) SetBorderStyle(s ui.Style) {
	this.BorderStyle = s
}
