package guest

import "time"

type Guest struct {
	ID         int64     `json:"id"`
	FullName   string    `json:"full_name"`
	Phone      string    `json:"phone"`
	RoomNumber string    `json:"room_number"`
	CheckIn    string    `json:"check_in"`
	CheckOut   string    `json:"check_out"`
	Note       string    `json:"note"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type UpsertRequest struct {
	FullName   string `json:"full_name"`
	Phone      string `json:"phone"`
	RoomNumber string `json:"room_number"`
	CheckIn    string `json:"check_in"`
	CheckOut   string `json:"check_out"`
	Note       string `json:"note"`
}
