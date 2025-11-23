package customwidgets

import (
	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

// The value of a tree node.
type NodeValue string

// Stringify the value of the node.
func (nv NodeValue) String() string {
	return string(nv)
}

// A custom tree widget that implements a set border style method.
type MyTree struct {
	widgets.Tree
}

// Create a new custom tree.
func NewMyTree() *MyTree {
	return &MyTree{
		*widgets.NewTree(),
	}
}

// Set the style of the border.
func (this *MyTree) SetBorderStyle(s ui.Style) {
	this.BorderStyle = s
}
