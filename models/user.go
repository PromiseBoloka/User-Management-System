package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Email               string     `json:"email" gorm:"size:100;unique;default:null"`
	Username            string     `json:"username" gorm:"size:50;unique;default:null"`
	FirstName           string     `json:"first_name" gorm:"size:50;not null"`
	LastName            string     `json:"last_name" gorm:"size:50;not null"`
	PasswordHash        string     `json:"-" gorm:"size:60;not null"`
	IsActive            bool       `json:"is_active" gorm:"default:true"`
	IsVerified          bool       `json:"is_verified" gorm:"default:false"`
	VerificationToken   string     `json:"-" gorm:"size:100"`
	ResetToken          string     `json:"-" gorm:"size:100"`
	ResetTokenExpires   *time.Time `json:"-"`
	FailedLoginAttempts int        `json:"failed_login_attempts" gorm:"default:0"`
	LockUntil           *time.Time `json:"-"`
	LastLogin           *time.Time `json:"last_login"`
	Password            string     `json:"password,omitempty" gorm:"-"`
}
