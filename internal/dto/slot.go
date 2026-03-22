package dto

import "time"

type Slot struct {
	ID     string    `json:"id"`
	RoomID string    `json:"roomId"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

type SlotsResponse struct {
	Slots []*Slot `json:"slots"`
}
