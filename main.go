package main

import (
	"flag"
	"log"

	"github.com/alebaldissera/circular-line-simulator/simulation"
	"github.com/alebaldissera/circular-line-simulator/tui"
)

func main() {
	var m, n, c int
	flag.IntVar(&m, "m", 2, "Number of train stations")
	flag.IntVar(&n, "n", 3, "Number of commuters")
	flag.IntVar(&c, "c", 2, "Train capacity")
	flag.Parse()

	if m < 2 {
		log.Fatalln("Number of stations must be greater or equals to 2")
	}

	if n <= m {
		log.Fatalln("Number of commuters must be greater than the number of stations")
	}

	if c >= n {
		log.Fatalln("The train capacity can't be greater than the number of commuters")
	}

	stations := []*simulation.Station{}
	for i := 0; i < m; i++ {
		stations = append(stations, simulation.NewStation(i))
	}

	commuters := []*simulation.Commuter{}
	for i := 0; i < n; i++ {
		c := simulation.NewCommuter(stations)
		commuters = append(commuters, c)
		c.Live()
	}

	train := simulation.NewTrain(c, stations)
	train.Live()

	tui.Tui(m, n, c, train, stations, commuters)
}
