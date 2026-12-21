package httpapi

import "time"

type CreateRoomDto struct {
	Name        string `json:"name"`
	RowCount    int    `json:"rowCount"`
	ColumnCount int    `json:"columnCount"`
}

type CreatedRoomDto struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type CreateMovieInputDto struct {
	Title string `json:"title"`
}

type CreatedMovieResponseDto struct {
	Id    int    `json:"id"`
	Title string `json:"title"`
}

type CreateScreeningDto struct {
	MovieId  int       `json:"movieId"`
	RoomId   int       `json:"roomId"`
	StartsAt time.Time `json:"startsAt"`
	EndsAt   time.Time `json:"endsAt"`
}

type CreteadScreeningDto struct {
	Id int `json:"id"`
}

type ErrorDto struct {
	Message string    `json:"message"`
	Time    time.Time `json:"time"`
}

func NewErrorDto(err error) *ErrorDto {
	return &ErrorDto{Message: err.Error(), Time: time.Now().UTC()}
}

type CreateSeatDto struct {
	Row    int `json:"row"`
	Column int `json:"column"`
}

type CreateBookingDto struct {
	ScreeningId int             `json:"screeningId"`
	Seats       []CreateSeatDto `json:"seats"`
}

type CreatedBookingDto struct {
	Id int `json:"id"`
}

type BookigWithStatus struct {
	Id     int    `json:"id"`
	Status string `json:"status"`
}
