package service

import (
	"errors"
	"fmt"
	"sync"

	"gitlab-hiring.cabify.tech/cabify/interviewing/car-pooling-challenge-go/service/model"
)

const MaxSeats = 6
const MinSeats = 4

var ErrNotFound = errors.New("not found")
var ErrDuplicatedID = errors.New("duplicated ID")
var ErrInvalidSeats = errors.New("invalid seats")
var ErrInvalidPassengers = errors.New("invalid passengers")

type CarPool struct {
	mu       sync.RWMutex
	cars     []*model.Car
	journeys []*model.Journey
	pending  []*model.Journey
}

func NewCarPool() *CarPool {
	return &CarPool{
		cars:     make([]*model.Car, 0),
		journeys: make([]*model.Journey, 0),
		pending:  make([]*model.Journey, 0),
	}
}

func (cp *CarPool) ResetCars(cars []*model.Car) error {
	cp.mu.Lock()
	defer cp.mu.Unlock()

	newCars := make([]*model.Car, 0, len(cars))
	seen := make(map[uint]struct{}, len(cars))

	for _, car := range cars {
		if car.MaxSeats < MinSeats || car.MaxSeats > MaxSeats {
			return ErrInvalidSeats
		}

		if _, exists := seen[car.ID]; exists {
			return ErrDuplicatedID
		}
		seen[car.ID] = struct{}{}

		car.AvailableSeats = car.MaxSeats

		newCars = append(newCars, car)
	}

	cp.cars = newCars
	cp.journeys = make([]*model.Journey, 0)
	cp.pending = make([]*model.Journey, 0)

	return nil
}

func (cp *CarPool) NewJourney(j *model.Journey) error {
	cp.mu.Lock()
	defer cp.mu.Unlock()

	for _, existing := range cp.journeys {
		if existing.ID == j.ID {
			return ErrDuplicatedID
		}
	}

	if j.Passengers == 0 || j.Passengers > MaxSeats {
		return ErrInvalidPassengers
	}

	cp.journeys = append(cp.journeys, j)
	cp.pending = append(cp.pending, j)

	cp.assignFair()

	return nil
}

func (cp *CarPool) Dropoff(journeyID uint) (*model.Car, error) {
	cp.mu.Lock()
	defer cp.mu.Unlock()

	var (
		journey *model.Journey
		idx     = -1
	)
	for i, j := range cp.journeys {
		if j.ID == journeyID {
			journey = j
			idx = i
			break
		}
	}

	if journey == nil {
		return nil, ErrNotFound
	}

	car := journey.AssignedTo

	cp.journeys = append(cp.journeys[:idx], cp.journeys[idx+1:]...)

	if car != nil {
		car.AvailableSeats += journey.Passengers
		cp.reassignFrom(car)
	} else {
		for i, p := range cp.pending {
			if p.ID == journeyID {
				cp.pending = append(cp.pending[:i], cp.pending[i+1:]...)
				break
			}
		}
	}

	return car, nil
}

func (cp *CarPool) Locate(journeyID uint) (car *model.Car, err error) {
	cp.mu.RLock()
	defer cp.mu.RUnlock()

	var journey *model.Journey
	for _, j := range cp.journeys {
		if j.ID == journeyID {
			journey = j
			break
		}
	}
	if journey == nil {
		return nil, ErrNotFound
	}
	if journey.AssignedTo != nil {
		car = journey.AssignedTo
	}
	return car, err
}

func (cp *CarPool) findCar(seats uint) (car *model.Car) {
	for _, c := range cp.cars {
		if c.AvailableSeats >= seats {
			car = c
			break
		}
	}
	return car
}

func (cp *CarPool) reassignFrom(car *model.Car) {
	if car == nil {
		return
	}

	for i, p := range cp.pending {
		if p.Passengers <= car.AvailableSeats {
			fmt.Printf(">> Car %d reassigned to journey %d\n", car.ID, p.ID)
			p.AssignedTo = car
			car.AvailableSeats -= p.Passengers

			cp.pending = append(cp.pending[:i], cp.pending[i+1:]...)
			break
		}
	}
}

func (cp *CarPool) assignFair() {
	for {
		assigned := false

		for i, g := range cp.pending {
			car := cp.findCar(g.Passengers)
			if car == nil {
				continue
			}

			g.AssignedTo = car
			car.AvailableSeats -= g.Passengers

			cp.pending = append(cp.pending[:i], cp.pending[i+1:]...)

			assigned = true
			break
		}

		if !assigned {
			return
		}
	}
}
