package models

import(
	"time"
)

type UserDatabase interface{
	CreateUser(u User) error
	GetUser(email string, password string)(User, error)
}

type User struct{
	ID  		uint 		`gorm:"primaryKey" json:"-"`
	Name 		string 		`json:"name"`
	Email		string		`json:"email"`
	Password	string		`json:"-"`
	CreatedAt	time.Time 	`gorm:"column:createdAt" json:"-"`
	UpdatedAt	time.Time 	`gorm:"column:updatedAt" json:"-"`
	Event		[]Event		`gorm:"foreignKey:UserID" json:"-"`
}