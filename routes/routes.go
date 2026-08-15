package routes

import(
	"net/http"
	"github.com/WDaily/ticketing/handler"
)

func CreateRouter() *http.ServeMux{
	r := http.NewServeMux()
	return r
}

func Routes(r *http.ServeMux,handlers handler.HandlerInterface){
	r.HandleFunc("GET /events", handlers.GetEvents)
	r.HandleFunc("GET /events/{name}/{date}", handlers.FindEvents)
	r.HandleFunc("GET /event/{eventId}", handlers.CustomEvent) 

	r.HandleFunc("POST /event/seat", handlers.CreateSeat)
	
	r.HandleFunc("POST /event/seat/{seatId}/payment", handlers.Payment)

	r.HandleFunc("POST /create", handlers.CreateAccount)
	r.HandleFunc("POST /login", handlers.Login)
	r.HandleFunc("POST /logout", handlers.Logout)
	r.HandleFunc("GET /refresh", handlers.Refresh)
	r.Handle("POST /user/event", Validate(http.HandlerFunc(handlers.UserEvent)))
	r.Handle("GET /user/events", Validate(http.HandlerFunc(handlers.UserEvents)))
	r.Handle("GET /user/event/{eventId}/tickets", Validate(http.HandlerFunc(handlers.UserTickets)))
}