package handler

import(
	"log"
	"net/http"

	"github.com/WDaily/ticketing/models"
	"github.com/WDaily/ticketing/util"
)

func(c *Handlers) CreateAccount(w http.ResponseWriter, r*http.Request){
	var pm models.User
	if err := ChangeFormat(r, &pm); err != nil{
		BadRequest(w, err)
		return
	}

	if err := c.ControlsInterface.CreateAccount(pm); err != nil{
		log.Println(err)
		InternalServerErr(w, err)
		return
	}
	StatusOk(w, map[string]string{"status":"created"})
}

func(c *Handlers) Login(w http.ResponseWriter, r*http.Request){
	var pm models.User
	if err := ChangeFormat(r, &pm); err != nil{
		BadRequest(w, err)
		return
	}

	user, err := c.ControlsInterface.Login(pm)
	if err != nil{
		log.Println(err)
		Unauthorized(w, err)
		return
	}

	a, err := util.Token(w, user)

	if err != nil{
		log.Println(err)
		InternalServerErr(w, err)
		return
	}

	StatusOk(w, map[string]string{"status":"created", "token": a})
}

func (c *Handlers) Logout(w http.ResponseWriter, r*http.Request){
	cookie, err := r.Cookie("token")
	if err != nil{
		BadRequest(w, err)
		return
	}

	cookie.Value = ""
	cookie.MaxAge = -1
	StatusOk(w, map[string]string{"status": "created"})
}

func (c *Handlers) Refresh(w http.ResponseWriter, r *http.Request){
	cookie, err := r.Cookie("token")
	if err != nil{
		Unauthorized(w, err)
		return
	}

	userId, err := util.Verify(cookie.Value)
	if err != nil{
		Unauthorized(w, err)
		return
	}

	var user models.User

	user.ID = userId

	a, err := util.Token(w, user)
	if err != nil{
		InternalServerErr(w, err)
		return
	}
	StatusOk(w, map[string]string{"status": "created", "token": a})
}