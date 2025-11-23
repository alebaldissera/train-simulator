package simulation

import (
	"time"

	circularbuffer "github.com/alebaldissera/circular-line-simulator/circular-buffer"
)

type Train struct {
	Commuters      []*Commuter
	Capacity       int
	currentStation *circularbuffer.CircularBuffer[*Station]
}

// Create a new train with the give capacity on the given line
func NewTrain(capacity int, line []*Station) *Train {
	return &Train{
		Capacity:       capacity,
		currentStation: circularbuffer.FromSlice(line),
		Commuters:      []*Commuter{},
	}
}

// Make the train alive.
func (this *Train) Live() {
	go func() {
		for {
			// Every second the train moves forward
			<-time.After(1 * time.Second)
			this.currentStation.Next()

			// Let the commuters exit the train
			for i := 0; i < len(this.Commuters); i++ {
				c := this.Commuters[i]
				if c.ArrivalStation.Index == this.currentStation.Get().Index {
					this.Commuters = append(this.Commuters[:i], this.Commuters[i+1:]...)
					this.CurrentStation().AcceptArrivingCommuter(c)
				}
			}

			// Let new commuters take the train
			newCommuters := this.CurrentStation().GetDepartingCommuters(this.FreeSeats())
			this.Commuters = append(this.Commuters, newCommuters...)
		}
	}()
}

// Get the number of free seats on the train.
func (this *Train) FreeSeats() int {
	return this.Capacity - len(this.Commuters)
}

// Get the station the train is.
func (this *Train) CurrentStation() *Station {
	return this.currentStation.Get()
}

// Get a slice of station around the current one.
func (this *Train) GetAdiacentStations(prev, succ int) []*Station {
	return this.currentStation.Interval(prev, succ)
}
