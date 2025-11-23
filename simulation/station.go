package simulation

import (
	"iter"

	"github.com/alebaldissera/circular-line-simulator/queue"
)

type Station struct {
	Index          int
	departureQueue *queue.Queue[Commuter]
}

// Create a new station with the give index.
func NewStation(index int) *Station {
	return &Station{
		Index:          index,
		departureQueue: queue.New[Commuter](),
	}
}

// Get a slice of commuters. The returned slice may have less commuter than the required amount.
func (this *Station) GetDepartingCommuters(amount int) []*Commuter {
	collect := []*Commuter{}
	for i, commuter := 0, this.departureQueue.Pop(); i < amount && commuter != nil; i, commuter = i+1, this.departureQueue.Pop() {
		collect = append(collect, commuter)
	}
	return collect
}

// Add the commuter to the departing queue.
func (this *Station) AcceptDepartingCommuter(commuter *Commuter) {
	this.departureQueue.Push(commuter)
}

// Accept a commuter exiting the train.
func (this *Station) AcceptArrivingCommuter(commuter *Commuter) {
	// Wake up the commuter
	commuter.arrivedAt <- this.Index
}

// Get an iterator over the waiting commuters.
func (this *Station) CommutersIter() iter.Seq[*Commuter] {
	return this.departureQueue.Iter()
}
