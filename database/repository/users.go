package database

import(
	"github.com/WDaily/ticketing/models"

	"gorm.io/gorm"
	"golang.org/x/crypto/bcrypt"
)

type userDb struct{
	db *gorm.DB
}

func NewUserDb(db* gorm.DB) models.UserDatabase{
	return &userDb{db}
}


func encryptPassword(user *models.User) error{
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(user.Password),bcrypt.DefaultCost)
	if err != nil{
		return err
	}
	user.Password = string(passwordHash)

	return nil
}

func (db*userDb) CreateUser(u models.User) error{
	if err := encryptPassword(&u); err != nil{
		return err
	}

	if err := db.db.Create(&u).Error; err != nil{
		return err
	}
	return nil
}

func (db * userDb) GetUser(email string, password string)(models.User, error){
	var user models.User
	if err := db.db.Where("email = ? AND password = ?",email, password).Find(&user).Error; err != nil{
		return models.User{}, err
	}
	return user, nil
}