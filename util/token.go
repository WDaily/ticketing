package util

import(
	"time"
	"net/http"
	"errors"
	"strings"
	
	"github.com/WDaily/ticketing/models"

	"github.com/golang-jwt/jwt/v5"
)

var refresh = []byte("privateNames")
var access = []byte("access")

func Token(w http.ResponseWriter, user models.User) (string, error){
	a, err := accessToken(user)
	if err != nil{
		return "", err
	}

	r, err := refreshToken(user)
	if err != nil{
		return "", err
	}
	
	setToken(w,r)
	return a, nil
}

func accessToken(user models.User)(string, error){
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user": user.ID,
		//"role": user.Role,
		"iat" : time.Now().Unix(),
		"exp": time.Now().Add(time.Second*10).Unix(),
	})
	
	t, err := token.SignedString(access)
	if err != nil{
		return  "",err
	}

	return t, nil
}

func refreshToken(user models.User) (string, error){
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user": user.ID,
		//"tokenId": user.Role,
		"iat" : time.Now().Unix(),
		"exp": time.Now().Add(time.Minute*1).Unix(),
	})
	
	t, err := token.SignedString(refresh)
	if err != nil{
		return "", err
	}

	return t, nil
}

func ValidateToken(r * http.Request) error{
	token, err := tokenFromUserRequest(r)
	if err != nil{
		return err
	}

	_, ok := token.Claims.(jwt.MapClaims)
	if ok && token.Valid {
		return nil
	}

	return errors.New("error: check user details")
}

func CurrentUser(r * http.Request) (uint, error){
	token, err := tokenFromUserRequest(r)
	if err != nil{
		return 0, err
	}

	claims,_ := token.Claims.(jwt.MapClaims)

	user:= uint(claims["user"].(float64))
	return user, nil
}

func tokenFromUserRequest(r* http.Request) (*jwt.Token, error){
	ts := r.Header.Get("Authorization")

	tsplit := strings.Split(ts, " ")

	if len(tsplit) == 2{ 
		token, err := jwt.Parse(tsplit[1], func(token* jwt.Token) (interface{}, error){
			return access, nil
		})
		return token, err
	}
	return nil, errors.New("Error: Token login again")
}

func Verify(t string) (uint, error){
	token, err := jwt.Parse(t, func(token* jwt.Token) (interface{}, error){
		return refresh, nil
	})
	if err != nil{
		return 0, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)

	user := uint(claims["user"].(float64))
	if ok && token.Valid {
		return user, nil
	}

	return 0, errors.New("Error: Login again then retry")
}

func setToken(w http.ResponseWriter, token string){
	http.SetCookie(w, &http.Cookie{
		Name:"token",
		Value: token,
		Path: "/",
		Expires:time.Now().Add(time.Minute*1),
		//SameSite: http.SameSiteNoneMode, confirm before using this attribute
		//Secure: true,
		//HttpOnly: true,
	}) 
}