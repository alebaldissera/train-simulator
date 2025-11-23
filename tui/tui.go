package tui

import (
	"fmt"
	"log"
	"time"

	circularbuffer "github.com/alebaldissera/circular-line-simulator/circular-buffer"
	customwidgets "github.com/alebaldissera/circular-line-simulator/custom-widgets"
	"github.com/alebaldissera/circular-line-simulator/simulation"
	ui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

// Generate a Terminal User Interface that updates once a second to view the changing data.
func Tui(m, n, c int, t *simulation.Train, stations []*simulation.Station, commuters []*simulation.Commuter) {
	if err := ui.Init(); err != nil {
		log.Fatalln("Unable to initialize UI")
	}
	defer ui.Close()

	// Config widget
	config := widgets.NewParagraph()
	config.Title = "Configuration"
	config.Text = fmt.Sprintf(" N.Stations(m) = %d, N.Commuters(n) = %d, T.Capacity(c) = %d", m, n, c)

	// Train current station
	currentStation := widgets.NewParagraph()
	currentStation.Title = "Train current station"

	// Free seats
	freeSeats := widgets.NewGauge()
	freeSeats.BarColor = ui.ColorRed
	freeSeats.Title = "Train free seats"
	freeSeats.Label = " "

	// Grid layout first row
	w, h := ui.TerminalDimensions()
	grid := ui.NewGrid()
	grid.SetRect(0, 0, w, 3)

	grid.Set(
		ui.NewRow(1.0,
			ui.NewCol(1.0/3, config),
			ui.NewCol(1.0/3, currentStation),
			ui.NewCol(1.0/3, freeSeats),
		),
	)

	// second row
	atHome := customwidgets.NewMyList()
	atHome.Title = "Commuters at home"
	atWork := customwidgets.NewMyList()
	atWork.Title = "Commuters at work"
	traveling := customwidgets.NewMyTree()
	traveling.Title = "Commuters traveling"
	waiting := customwidgets.NewMyTree()
	waiting.Title = "Commuters waiting"

	// Second row layout
	grid2 := ui.NewGrid()
	grid2.SetRect(0, 3, w, h)
	grid2.Set(
		ui.NewRow(1,
			ui.NewCol(1.0/4, atHome),
			ui.NewCol(1.0/4, atWork),
			ui.NewCol(1.0/4, traveling),
			ui.NewCol(1.0/4, waiting),
		),
	)

	ui.Render(grid, grid2)

	ticker := time.NewTicker(time.Second)
	uiEvents := ui.PollEvents()

	// Circular buffer to handle the scrollable elements of the view
	scrollableElements := circularbuffer.FromSlice([]customwidgets.Scrollable{atHome, atWork, traveling, waiting})
	scrollableElements.Get().SetBorderStyle(ui.Style{
		Fg: ui.ColorBlue,
		Bg: ui.StyleClear.Bg,
	})

	for {
		select {
		case e := <-uiEvents:
			switch e.ID {
			case "<Resize>":
				w, h := ui.TerminalDimensions()
				grid.SetRect(0, 0, w, 3)
				grid2.SetRect(0, 3, w, h)
				ui.Clear()
				ui.Render(grid, grid2)
			case "<Tab>":
				scrollableElements.Get().SetBorderStyle(ui.Style{
					Fg: ui.ColorWhite,
					Bg: ui.StyleClear.Bg,
				})
				scrollableElements.Next()
				scrollableElements.Get().SetBorderStyle(ui.Style{
					Fg: ui.ColorBlue,
					Bg: ui.StyleClear.Bg,
				})
			case "<Up>":
				scrollableElements.Get().ScrollUp()
			case "<Down>":
				scrollableElements.Get().ScrollDown()
			case "q", "<C-c>":
				ui.Clear()
				return
			}

		case <-ticker.C:
			freeSeats.Percent = int((1 - float32(t.FreeSeats())/float32(t.Capacity)) * 100.0)
			freeSeats.Label = fmt.Sprintf("%d / %d", t.FreeSeats(), t.Capacity)
			currentStation.Text = fmt.Sprintf("%d", t.CurrentStation().Index)

			uuidsAtHome := []string{}
			uuidsAtWork := []string{}
			for _, c := range commuters {
				switch c.State {
				case simulation.COMMUTER_STATE_AT_HOME:
					uuidsAtHome = append(uuidsAtHome, c.Uuid)
				case simulation.COMMUTER_STATE_AT_WORK:
					uuidsAtWork = append(uuidsAtWork, c.Uuid)
				}
			}
			atHome.Rows = uuidsAtHome
			atWork.Rows = uuidsAtWork

			travelingNodes := []*widgets.TreeNode{}
			for _, c := range t.Commuters {
				travelingNodes = append(travelingNodes, &widgets.TreeNode{
					Value: customwidgets.NodeValue(c.Uuid),
					Nodes: []*widgets.TreeNode{{
						Value: customwidgets.NodeValue(fmt.Sprintf("Destination stations %d", c.ArrivalStation.Index)),
					}},
				})
			}
			traveling.SetNodes(travelingNodes)
			traveling.ExpandAll()

			stationNodes := []*widgets.TreeNode{}
			for _, s := range stations {
				commutersNodes := []*widgets.TreeNode{}
				for c := range s.CommutersIter() {
					commutersNodes = append(commutersNodes, &widgets.TreeNode{
						Value: customwidgets.NodeValue(c.Uuid),
						Nodes: []*widgets.TreeNode{{
							Value: customwidgets.NodeValue(fmt.Sprintf("Destination station: %d", c.ArrivalStation.Index)),
						}},
					})
				}
				stationNodes = append(stationNodes, &widgets.TreeNode{
					Value: customwidgets.NodeValue(fmt.Sprintf("Station: %d Commuters: %d", s.Index, len(commutersNodes))),
					Nodes: commutersNodes,
				})
			}
			waiting.SetNodes(stationNodes)
			waiting.ExpandAll()

			line := ">>--"
			for _, s := range t.GetAdiacentStations(3, 3) {
				if s.Index == t.CurrentStation().Index {
					line += "T--"
				} else {
					line += fmt.Sprintf("%d--", s.Index)
				}
			}
			line += ">>"

			currentStation.Text = line

			ui.Render(grid, grid2)
		}
	}
}
