package todo

import "time"

type Todo struct {
	id        uint64
	content   string
	completed bool
	createdAt time.Time
}
