package entity

import "time"

type Screening struct {
	Id       int
	MovieId  int
	RoomId   int
	StartsAt time.Time
	EndsAt   time.Time
}
