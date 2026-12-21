package entity

type Room struct {
	Id          int
	Name        string
	RowCount    int
	ColumnCount int
}

const RoomMaxRowCount = 10
const RoomMaxColumnCount = 15
