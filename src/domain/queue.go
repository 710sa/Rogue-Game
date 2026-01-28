package domain

type Queue struct {
	pos  []Position
	head int
	tail int
}

func NewQueue(size int) *Queue {
	if size == 0 {
		size = 64
	}

	return &Queue{
		pos: make([]Position, size),
	}
}

func (q *Queue) enqueue(p Position) {
	if q.tail == len(q.pos) {
		newSize := len(q.pos) * 2
		newPos := make([]Position, newSize)
		copy(newPos, q.pos[q.head:q.tail])
		q.tail -= q.head
		q.head = 0
		q.pos = newPos
	}

	q.pos[q.tail] = p
	q.tail++
}

func (q *Queue) dequeue() Position {
	if q.head == q.tail {
		return Position{}
	}

	if q.head > len(q.pos)/2 {
		q.compress()
	}

	p := q.pos[q.head]
	q.head++
	return p
}

func (q *Queue) isEmpty() bool {
	return q.head == q.tail
}

func (q *Queue) lengh() int {
	return q.tail - q.head
}

func (q *Queue) compress() {
	if q.head == 0 {
		return
	}

	n := q.lengh()
	if n > 0 {
		copy(q.pos, q.pos[q.head:q.tail])
		q.head = 0
		q.tail = n
	}
}
