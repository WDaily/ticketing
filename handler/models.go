package handler

import(
	"net/http"
	"github.com/WDaily/ticketing/controls"
)

type HandlerInterface interface{
	FindEvents(w http.ResponseWriter, r*http.Request)
	CustomEvent(w http.ResponseWriter, r*http.Request)
	GetEvents(w http.ResponseWriter, r*http.Request)

	UserEvent(w http.ResponseWriter, r*http.Request)
	UserEvents(w http.ResponseWriter, r*http.Request)
	UserTickets(w http.ResponseWriter, r*http.Request)

	CreateSeat(w http.ResponseWriter, r*http.Request)
	GetSeats(w http.ResponseWriter, r*http.Request)

	Payment(w http.ResponseWriter, r*http.Request)

	GetReceipt(w http.ResponseWriter, r*http.Request)

	CreateAccount(w http.ResponseWriter, r*http.Request)
	Login(w http.ResponseWriter, r*http.Request)
	Logout(w http.ResponseWriter, r*http.Request)
	Refresh(w http.ResponseWriter, r*http.Request)
} 

type Handlers struct{
	ControlsInterface controls.ControlsInterface
}

func NewHandlers(ci controls.ControlsInterface) HandlerInterface{
	return &Handlers{
		ControlsInterface: ci,
	}
}