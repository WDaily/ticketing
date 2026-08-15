package handler

import(
	"testing"
	"net/http"
	"net/http/httptest"
	"errors"
	"strings"

	"github.com/WDaily/ticketing/models"
	"github.com/WDaily/ticketing/controls"
)

type paymentInterface struct{
	controls.ControlsInterface
	PaymentFunc		func(seatIds []uint, payment *models.Payment) error
}

func (m*paymentInterface) Payment(seatIds []uint, payment *models.Payment) error{
	return m.PaymentFunc(seatIds, payment)
}


func TestPayment(t *testing.T){

	paymentRequest := `{
		"totalSeats" :5,
		"totalAmount": 10000
	}`

	cases := []struct{
		name 			string 
		requestValue 	string
		request 		string
		behaviour 		func(seatIds []uint, payment *models.Payment) error
		expectedStatus 	int
	}{
		{
			name: "success",
			requestValue:"1-2-3-4-5" , 
			request:paymentRequest,
			behaviour: func(seatIds []uint, payment *models.Payment) error{
				
				return nil
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Database error ",
			requestValue:"1-2-3-4-5",
			request:paymentRequest,
			behaviour: func(seatIds []uint, payment *models.Payment) error{
				
				return errors.New("database error occurred")
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name: "Invalid request",
			requestValue:"1-2-3-4-5",
			request:"invalid request" ,
			behaviour:nil,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Route error",
			requestValue:"a",
			request:paymentRequest,
			behaviour: nil,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range cases{
		t.Run(tt.name, func(t *testing.T){

			paymentControls := &paymentInterface{PaymentFunc: tt.behaviour}
			ctrls := NewHandlers(paymentControls)

			req, err := http.NewRequest("POST", "event/seat/"+tt.requestValue+"/payment" , strings.NewReader(tt.request))

			if err != nil{
				t.Errorf("Error occured: %v", err)
			}

			req.SetPathValue("seatId", tt.requestValue)
			rr := httptest.NewRecorder()

			ctrls.Payment(rr, req)

			if rr.Code != tt.expectedStatus{
				t.Errorf("Wrong status code returned: got %d want %d ", rr.Code, tt.expectedStatus)
			}
		})
	}

}