package handler 

import(
	"net/http"

	"github.com/WDaily/ticketing/models"
	"github.com/WDaily/ticketing/util"
)
func (c *Handlers) CreateSeat(w http.ResponseWriter, r*http.Request){

	/*Id, err := util.ToInteger(r.PathValue("sectionId"))
	if err != nil{
		BadRequest(w,err)
		return
	}*/

	var seatModel []models.Seat
	if err := ChangeFormat(r, &seatModel); err != nil{
		BadRequest(w,err)
		return
	}

	seatids, err := c.ControlsInterface.CreateSeat(/*uint(Id),*/ seatModel)
	if err != nil {
		InternalServerErr(w,err)
		return
	}

	StatusOk(w, map[string]string{"seatids": seatids})
}

func (c * Handlers) GetSeats(w http.ResponseWriter, r*http.Request) {
	
	eventId,err := util.ToInteger(r.PathValue("eventId"))
	if err != nil{
		BadRequest(w,err)
		return
	}

	seats, err := c.ControlsInterface.GetSeats(/*r.Context(),*/uint(eventId))
	if err != nil{
		InternalServerErr(w,err)
		return
	}

	StatusOk(w,seats)
}