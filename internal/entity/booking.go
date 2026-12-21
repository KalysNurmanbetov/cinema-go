package entity

import (
	"fmt"
	"time"
)

type BookingSeat struct {
	RowNumber    int
	ColumnNumber int
}

type BookingStatus struct {
	value string
}

func (bs BookingStatus) GetValue() string {
	return bs.value
}

func GetBookingStatusFromString(str string) (BookingStatus, error) {
	switch str {
	case BookingStatusPending.value:
		return BookingStatusPending, nil
	case BookingStatusConfirmed.value:
		return BookingStatusConfirmed, nil
	case BookingStatusExpired.value:
		return BookingStatusExpired, nil
	case BookingStatusConfirmed.value:
		return BookingStatusConfirmed, nil
	default:
		return BookingStatus{}, fmt.Errorf(`cannot create booking status from "%s"`, str)
	}
}

var (
	BookingStatusPending   BookingStatus = BookingStatus{value: "pending"}
	BookingStatusConfirmed BookingStatus = BookingStatus{value: "confirmed"}
	BookingStatusExpired   BookingStatus = BookingStatus{value: "expired"}
	BookingStatusCanceled  BookingStatus = BookingStatus{value: "canceled"}
)

type Booking struct {
	Id          int
	ScreeningId int
	Seats       []BookingSeat
	Status      BookingStatus
	ExpiresAt   time.Time
}

const BookingDuration = time.Minute * 5
