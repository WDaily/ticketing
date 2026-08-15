package handler 

import(
	//"fmt"
	"net/http"
	"strings"

	"github.com/WDaily/ticketing/models"
	"github.com/WDaily/ticketing/util"
)

func (c*Handlers) Payment(w http.ResponseWriter, r*http.Request){
	seatIds := strings.Split(r.PathValue("seatId"), "-")
	var seats []uint
	for i := range seatIds{
		seat, err := util.ToInteger(seatIds[i])
		if err != nil{
			BadRequest(w,err)
			return
		}
		seats = append(seats, uint(seat))
	}

	var paymentModel models.Payment
	if err := ChangeFormat(r, &paymentModel); err != nil{
		BadRequest(w,err)
		return
	}

	err := c.ControlsInterface.Payment(seats, &paymentModel)
	if err != nil{
		InternalServerErr(w,err)
		return
	}

	StatusOk(w, map[string]string{"status":"processed"})
}