package entity

import (
	"errors"
	"fmt"
)

var (
	ErrBookingSeatsTaken             = errors.New("booking seats already taken")
	ErrBookingNotFound               = errors.New("booking is not found")
	ErrBookingAlreadyConfirmed       = errors.New("booking is already canceled")
	ErrBookingAlreadyExpired         = errors.New("booking is already expired")
	ErrBookingAlreadyCanceled        = errors.New("booking is already canceled")
	ErrBookingSeatsAreEmpty          = errors.New("seats are not defined")
	ErrBookingSeatsScreeningMismatch = errors.New("seat screening does not match booking screening")
)

var (
	ErrRoomNameNotDefined     = errors.New("name should be defined")
	ErrRoomRowCountInvalid    = fmt.Errorf("row should be greater than zero and less than %d", RoomMaxRowCount+1)
	ErrRoomColumnCountInvalid = fmt.Errorf("column should be greater than zero and less than %d", RoomMaxColumnCount+1)
)

var (
	ErrMovieTitleNotDefined = errors.New("title should be defined")
	ErrMovieDuplicateTitle  = errors.New("title already exists")
)

var (
	ErrScreeningStartAfterEnd       = errors.New("screening start time must be before end time")
	ErrScreeningOverlap             = errors.New("screening overlaps with an existing screening in this room")
	ErrScreeningMovieOrRoomNotFound = errors.New("movie or room were not found")
)
