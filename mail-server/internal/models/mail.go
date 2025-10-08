package models

import (
	"time"
)

type Mail struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	From          string    `json:"from" gorm:"not null"`
	To            string    `json:"to" gorm:"not null"`
	ForwardedFrom string    `json:"forwardedFrom" gorm:"not null"`
	Subject       string    `json:"subject"`
	Body          string    `json:"body"`
	Preview       string    `json:"preview"`
	Date          time.Time `json:"date" gorm:"not null"`
	Read          bool      `json:"read" gorm:"default:false"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type VirtualAddress struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Address     string    `json:"address" gorm:"uniqueIndex;not null"`
	MainMail    string    `json:"mainMail" gorm:"not null"`
	Active      bool      `json:"active" gorm:"default:true"`
	MailCount   int       `json:"mailCount" gorm:"default:0"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type Domain struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"uniqueIndex;not null"`
	MainMail  string    `json:"mainMail" gorm:"not null"`
	Active    bool      `json:"active" gorm:"default:true"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
