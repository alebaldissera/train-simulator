package simulation

import (
	"math/rand"
	"time"

	"github.com/google/uuid"
)

const (
	COMMUTER_STATE_AT_HOME    = "AT_HOME"
	COMMUTER_STATE_GOING_WORK = "GOING_WORK"
	COMMUTER_STATE_AT_WORK    = "AT_WORK"
	COMMUTER_STATE_GOING_HOME = "GOING_HOME"
)

type Commuter struct {
	Uuid             string
	State            string
	DepartureStation *Station
	ArrivalStation   *Station
	arrivedAt        chan int
}

// Create a new commuter that travels on the given line.
// The commuter picks random departure and arrival stations.
func NewCommuter(stations []*Station) *Commuter {
	nStation := len(stations)
	a, d := rand.Int()%nStation, rand.Int()%nStation

	for a == d {
		d = rand.Int() % nStation
	}

	c := &Commuter{
		Uuid:             uuid.New().String(),
		State:            COMMUTER_STATE_AT_HOME,
		arrivedAt:        make(chan int),
		DepartureStation: stations[d],
		ArrivalStation:   stations[a],
	}

	return c
}

// Make the commuter alive.
func (c *Commuter) Live() {
	go func() {
		for {
			switch c.State {
			case COMMUTER_STATE_AT_HOME:
				// The commuter is at home, it will wait for a random time than goes to the stations ad wait for the train
				<-time.After(time.Second * time.Duration(rand.Int()%20))
				c.State = COMMUTER_STATE_GOING_WORK
				c.DepartureStation.departureQueue.Push(c)

			case COMMUTER_STATE_AT_WORK:
				// The commuter is at work, it will wait for a random time than goes to the stations ad wait for the train
				<-time.After(time.Second * time.Duration(rand.Int()%10))
				c.State = COMMUTER_STATE_GOING_HOME
				c.DepartureStation.departureQueue.Push(c)

			case COMMUTER_STATE_GOING_HOME:
				// The commuter is going home, it will sleep until it exits the station, then it switch the arrival and destination station
				<-c.arrivedAt
				c.State = COMMUTER_STATE_AT_HOME
				c.ArrivalStation, c.DepartureStation = c.DepartureStation, c.ArrivalStation

			case COMMUTER_STATE_GOING_WORK:
				// The commuter is going to work, it will sleep until it exits the station, then it switch the arrival and destination station
				<-c.arrivedAt
				c.State = COMMUTER_STATE_AT_WORK
				c.ArrivalStation, c.DepartureStation = c.DepartureStation, c.ArrivalStation
			}
		}
	}()
}
