package auth

import "time"

type UserEntity struct {
	ID             string    `json:"id"`
	Email          string    `json:"email"`
	HashedPassword string    `json:"hashed_password"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

var userData = []UserEntity{
	{
		ID:             "123123123",
		Email:          "john.smith@gmail.com",
		HashedPassword: "$2a$10$2ua3JRKl8WxqVbmM/QfJNeVGklEMsQTaOGM/OiDVBftsBR7Hwf8Ji",
		CreatedAt:      time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC),
		UpdatedAt:      time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC),
	},
}
