package controls

import(
	//"context"
	"fmt"
	"strings"
	"github.com/WDaily/ticketing/models"
)

func (c*Controls) CreateSeat(seat []models.Seat) (string, error){
	if err := c.SeatDatabase.AddSeat(&seat); err != nil{
		return "",err
	}

	var seatids []string
	for i := range seat{
		seatids = append(seatids, fmt.Sprintf("%d", seat[i].ID))
	}
	
	return strings.Join(seatids,"-") ,nil
}

func (c*Controls) GetSeats(/*ctx context.Context, */eventId uint) ([]models.Seat,error){

	/*var cacheSeats []models.Seat

	key := fmt.Sprintf("cache: %s,%d","seats",eventId)

	present, err := c.Cache.Get(ctx, key, &cacheSeats)

	if present{
		return cacheSeats, nil
	}

	if err != nil{
		return []models.Seat{}, err
	}*/

	seats,err := c.SeatDatabase.GetSeats(eventId)

	if err != nil {
		return []models.Seat{},err
	}

	/*if err := c.Cache.Set(ctx, key, seats); err != nil{
		return []models.Seat{}, err
	}*/

	return seats,err
}