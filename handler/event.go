package handler 

import(
	"net/http"

	"github.com/WDaily/ticketing/models"
	"github.com/WDaily/ticketing/util"
)

func (c*Handlers) FindEvents(w http.ResponseWriter, r*http.Request){

	Events, err := c.ControlsInterface.FindEvents(/*r.Context(), */r.PathValue("name"), r.PathValue("date"))
	if err != nil {
		InternalServerErr(w,err)
		return
	}

	StatusOk(w, Events)
}

func (c * Handlers) CustomEvent(w http.ResponseWriter, r*http.Request) {

	eventId, err := util.ToInteger(r.PathValue("eventId"))
	if err != nil{
		BadRequest(w,err)
		return
	}

	event, err := c.ControlsInterface.CustomEvent(uint(eventId))
	if err != nil{
		InternalServerErr(w,err)
		return
	}

	StatusOk(w,event)
}

func (c*Handlers) GetEvents(w http.ResponseWriter, r*http.Request){

	events, err := c.ControlsInterface.Events(/*r.Context()*/)
	if err != nil {
		InternalServerErr(w,err)
		return
	}

	StatusOk(w, events)
}

func(c *Handlers) UserEvent(w http.ResponseWriter, r*http.Request){
	var pm models.Event
	if err := ChangeFormat(r, &pm); err != nil{
		BadRequest(w,err)
		return
	}

	user, err := util.CurrentUser(r)
	if err != nil{
		BadRequest(w, err)
		return
	}

	pm.UserID = user
	
	if err := c.ControlsInterface.CreateEvent(pm); err != nil{
		InternalServerErr(w,err)
		return
	}
	StatusOk(w, map[string]string{"Status": "Created"})
}

func(c *Handlers) UserEvents(w http.ResponseWriter, r*http.Request){	
	user, err := util.CurrentUser(r)
	if err != nil{
		BadRequest(w, err)
		return
	}
	
	events, err := c.ControlsInterface.UserEvents(user)
	if err != nil{
		InternalServerErr(w,err)
		return
	}
	StatusOk(w, events)
}

func(c *Handlers) UserTickets(w http.ResponseWriter, r*http.Request){	
	eventId, err := util.ToInteger(r.PathValue("eventId"))
	if err != nil{
		BadRequest(w,err)
		return
	}
	
	events, err := c.ControlsInterface.UserTickets(uint(eventId))
	if err != nil{
		InternalServerErr(w,err)
		return
	}
	StatusOk(w, events)
}