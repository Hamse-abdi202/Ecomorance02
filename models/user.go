package models

import "time"

type User struct {
	ID         uint      `json:"id"`
	Name       string    `json:"name"`
	Email      string    `json:"email" gorm:"uniqueIndex"`
	Password   string    `json:"-"`
	//  Password  string 	`json:"-"` 
	Address    string    `json:"Address"`
	Created_at time.Time  `json:"created_at"`
	Updated_at time.Time `json:"Updated_at"`
}