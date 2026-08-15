package controls

import(
	"time"
	"github.com/WDaily/ticketing/models"
)

func (c*Controls) Payment(seatIds []uint, payment *models.Payment) error{

	reference, err := c.PaymentService.Process(payment.Amount, payment.Number)
	if err != nil{
		return err
	}

	payment.PaymentRef = reference

	err = c.PaymentDatabase.AddPayment(payment)
	if err != nil{
		return err
	}

	for i := range seatIds{

		seat, err := c.SeatDatabase.GetSeat(seatIds[i])
		if err != nil{
			return err
		}

		t := time.Now().UTC()

		seat.Booked = "Booked"
		seat.BookedAt = t.Format("15:04:05")
		seat.PaymentID = payment.ID

		if err := c.SeatDatabase.UpdateSeat(&seat); err != nil{
			return err
		}
	}
	return nil
}