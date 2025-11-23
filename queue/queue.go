// Simple FIFO Queue, thread safe.
package queue

import (
	"iter"
	"sync"
)

type queueElement[T any] struct {
	element *T
	next    *queueElement[T]
}

// Simple FIFO Queue, thread safe.
type Queue[T any] struct {
	first *queueElement[T]
	last  *queueElement[T]
	lock  sync.Mutex
}

// Create a new empty queue.
func New[T any]() *Queue[T] {
	return &Queue[T]{
		first: nil,
		last:  nil,
	}
}

// Insert the give element at the end of the queue.
func (q *Queue[T]) Push(element *T) {
	q.lock.Lock()
	defer q.lock.Unlock()

	newEl := &queueElement[T]{
		element: element,
		next:    nil,
	}

	if q.last != nil {
		q.last.next = newEl
		q.last = newEl
	} else {
		q.first = newEl
		q.last = newEl
	}
}

// Pop the first element of the queue.
func (q *Queue[T]) Pop() *T {
	q.lock.Lock()
	defer q.lock.Unlock()

	if q.first == nil {
		return nil
	}

	ret := q.first
	q.first = q.first.next

	if q.first == nil {
		q.last = nil
	}
	return ret.element
}

// Get an iterator over the queue, do not add or remove any element.
func (q *Queue[T]) Iter() iter.Seq[*T] {
	return func(yield func(*T) bool) {
		e := q.first
		for e != nil {
			if !yield(e.element) {
				return
			}
			e = e.next
		}
	}
}
