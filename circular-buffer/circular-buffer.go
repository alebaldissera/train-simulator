// A simple circular buffer implementation.
package circularbuffer

import "math"

type bufferElement[T any] struct {
	element T
	next    *bufferElement[T]
	prev    *bufferElement[T]
}

// A simple circular buffer implementation.
type CircularBuffer[T any] struct {
	currentElement *bufferElement[T]
	numEl          int
}

// Create a circular buffer from a slice of elements.
func FromSlice[T any](src []T) *CircularBuffer[T] {
	firstEl := &bufferElement[T]{
		element: src[0],
	}

	lastEl := &bufferElement[T]{
		element: src[len(src)-1],
		next:    firstEl,
	}
	firstEl.prev = lastEl

	e := firstEl
	for _, s := range src[1 : len(src)-1] {
		nextEl := &bufferElement[T]{
			element: s,
			prev:    e,
		}

		e.next = nextEl
		e = nextEl
	}
	e.next = lastEl
	lastEl.prev = e

	return &CircularBuffer[T]{
		currentElement: firstEl,
		numEl:          len(src),
	}
}

// Get the current element the buffer is pointing.
func (this *CircularBuffer[T]) Get() T {
	return this.currentElement.element
}

// Move the buffer forward to the next element.
func (this *CircularBuffer[T]) Next() {
	this.currentElement = this.currentElement.next
}

// Move the buffer backwards to the previous element.
func (this *CircularBuffer[T]) Prev() {
	this.currentElement = this.currentElement.prev
}

// Get a slice of elements around the current element given a previous and successive amount of element.
// If the interval is greater the the number of elements in the buffer, the slice contains all the elements of the buffer. The current element of the buffer is at the center of the slice.
func (this *CircularBuffer[T]) Interval(prev, succ int) []T {
	if prev+succ+1 > this.numEl {
		prev = int(math.Trunc(float64((this.numEl - 1)) / 2))
		succ = int(math.Ceil(float64((this.numEl - 1)) / 2))
	}

	ret := []T{}

	startEl := this.currentElement
	for i := 0; i < prev; i++ {
		startEl = startEl.prev
	}

	for i := 0; i < succ+prev+1; i++ {
		ret = append(ret, startEl.element)
		startEl = startEl.next
	}

	return ret
}
