package controls

import(
	"testing"
	"errors"

	"github/WDaily/ticketing/models"
)

type MockPaymentDb struct{
	AddPaymentFunc func(payment *models.Payment) error
}

func(m*MockPaymentDb) AddPayment(payment *models.Payment) error{
	return m.PaymentFunc(payment)
}

type MockSeatDb struct{
	models.SeatDatabase
	GetSeatFunc		func(seatId uint)(models.Seat,error)
	UpdateSeatFunc	func(seat *models.Seat) error
}

func(m*MockSeatDb) GetSeat(seatId uint) (models.Seat, error){
	return m.GetSeatFunc(seatId)
}

func(m*MockSeatDb) UpdateSeat(seat *models.Seat) error{
	return m.UpdateSeatFunc(seat)
}

func TestPayment(t*testing.T){
	paymentRequest := &models.Payment{TotalAmount:5000, TotalSeats:5}

	cases := []struct{
		name			string
		seatsParameter	[]uint
		paymentInput	*models.Payment
		paymentFunc		func(payment *models.Payment) error
		seatsFunc 		func(seatId uint) (models.Seat, error)
		updateSeat 		func(seat *models.Seat) error
		expectErr 		bool
	}{
		{
			name: "Success",
			seatsParameter: []uint{1,2,3,4,5},
			paymentInput: paymentRequest,
			paymentFunc: func(payment *models.Payment) error{
				payment.ID = 1
				return nil
			},
			seatsFunc: func(seatId uint)(models.Seat, error){
				return models.Seat{ID:seatId}, nil
			},
			updateSeat: func(seat *models.Seat)error{
				if seat.Booked != "Booked"{
					return errors.New("Error: Seat.Booked not correctly mapped")
				}
				if seat.PaymentID != 1{
					return errors.New("Error: seat.PaymentID not corrctly mapped")
				}
				return nil
			},
			expectErr:false,
		},
		{
			name: "Payment Database Error",
			seatsParameter: []uint{1,2,3,4,5},
			paymentInput: paymentRequest,
			paymentFunc: func(payment *models.Payment) error{
				return errors.New("Error: Payment Database")
			},
			seatsFunc: nil,
			updateSeat: nil,
			expectErr: true,
		},
		{
			name: "Get Seat Error",
			seatsParameter: []uint{1,2,3,4,5},
			paymentInput: paymentRequest,
			paymentFunc: func(payment *models.Payment) error{
				payment.ID = 1
				return nil
			},
			seatsFunc: func(seatId uint)(models.Seat, error){
				return models.Seat{}, errors.New("Error: Seats Retrieval Error")
			},
			updateSeat: nil,
			expectErr: true,
		},
		{
			name: "Update seats Error",
			seatsParameter: []uint{1,2,3,4,5},
			paymentInput: paymentRequest,
			paymentFunc: func(payment *models.Payment) error{
				return expectedEvents, nil
			},
			seatsFunc: func(seatId uint)(models.Seat, error){
				return models.Seat{ID:seatId}, nil
			},
			updateSeat: func(seat *models.Seat)error{
				
				return errors.New("Error: Update seat")
			},
			expectErr: true,
		},
	}

	for _, tt := range cases{
		t.Run(tt.name, func(t*testing.T){
			paymentInterface := MockPaymentDb{AddPaymentFunc: tt.paymentFunc}
			seatInterface := MockSeatDb{GetSeatFunc: tt.seatsFunc, UpdateSeatFunc: tt.updateSeat}
			ctrls := NewControls(&MockEventDb, &seatInterface, &paymentInterface, &MockReceiptDb{})

			err := ctrls.Payment(tt.seatsParameter, tt.paymentInput)

			if (err != nil) != tt.expectErr {
				t.Errorf("Error occured %v, but errOr expected %v", err, tt.expectErr)
			}
		})
	}
}