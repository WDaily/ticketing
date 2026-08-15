package controls

import(
	"errors"
	"database/sql"
	"github.com/WDaily/ticketing/models"
)

func(c *Controls) CreateAccount(u models.User) error{
	_, err := c.UserDatabase.GetUser(u.Email, u.Password)
	
	if errors.Is(err, sql.ErrNoRows) {
		if err := c.UserDatabase.CreateUser(u); err != nil{
			return err
		}
	}else{
		return err
	}

	return nil
}

func(c *Controls) Login(u models.User) (models.User, error){

	user, err := c.UserDatabase.GetUser(u.Email, u.Password)
	
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, errors.New("User Account Does Not Exist")
	}else{
		return models.User{}, err
	}

	/*if err := c.UserDatabase.ValidatePassword(u.Password, user); err != nil{
		return models.User{}, err
	}
	*/

	return user, nil
}