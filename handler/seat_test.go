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

type seatInterface struct{
	controls.ControlsInterface
	CreateSeatFunc	func(eventId uint, seat *models.Seat) error
	GetSeatsFunc	func(eventId uint) ([]models.Seat, error)
}

func (m*seatInterface) CreateSeat(eventId uint, seat *models.Seat) error{
	return m.CreateSeatFunc(eventId, seat)
}

func (m*seatInterface) GetSeats(eventId uint) ([]models.Seat, error){
	return m.GetSeatsFunc(eventId)
}

func TestCreateSeat(t *testing.T){

	seatRequest := `{
		"passangerNames" :"Passanger Name",
		"booked": "selected",
		"seatNo":"A1"
	}`

	cases := []struct{
		name 			string
		requestValue 	string
		request 		string
		behaviour 		func(eventId uint, seat *models.Seat) error 
		expectedStatus 	int
	}{
		{
			name: "success",
			requestValue:"1" , 
			request:seatRequest,
			behaviour: func(eventId uint, seat *models.Seat) error{
				
				return nil
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Database error ",
			requestValue:"1",
			request:seatRequest,
			behaviour: func(eventId uint, seat *models.Seat) error{
				
				return errors.New("database error occurred")
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name: "Invalid request",
			requestValue:"1",
			request:"invalid request" ,
			behaviour:nil,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Route error",
			requestValue:"a",
			request:seatRequest,
			behaviour: nil,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range cases{
		t.Run(tt.name, func(t *testing.T){

			seatControls := &seatInterface{CreateSeatFunc: tt.behaviour}
			ctrls := NewHandlers(seatControls)

			req, err := http.NewRequest("POST", "event/"+tt.requestValue+"/seat" , strings.NewReader(tt.request))

			if err != nil{
				t.Errorf("Error occured: %v", err)
			}

			req.SetPathValue("eventId", tt.requestValue)
			rr := httptest.NewRecorder()

			ctrls.CreateSeat(rr, req)

			if rr.Code != tt.expectedStatus{
				t.Errorf("Wrong status code returned: got %d want %d ", rr.Code, tt.expectedStatus)
			}
		})
	}

}

func TestGetSeats(t *testing.T){

	cases := []struct{
		name 			string 
		requestValue 	string
		behaviour 		func(eventId uint) ([]models.Seat, error) 
		expectedStatus 	int
	}{
		{
			name: "success",
			requestValue:"1", 
			behaviour: func(eventId uint) ([]models.Seat, error){

				return []models.Seat{}, nil
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Database error ",
			requestValue:"1",
			behaviour: func(eventId uint) ([]models.Seat, error){
				
				return []models.Seat{}, errors.New("database error occurred")
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name: "Route error",
			requestValue:"a",
			behaviour: nil,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range cases{
		t.Run(tt.name, func(t *testing.T){

			seatControls := &seatInterface{GetSeatsFunc: tt.behaviour}
			ctrls := NewHandlers(seatControls)

			req, err := http.NewRequest("POST", "event/"+tt.requestValue+"/seat" , nil)

			if err != nil{
				t.Errorf("Error occured: %v", err)
			}

			req.SetPathValue("eventId", tt.requestValue)
			rr := httptest.NewRecorder()

			ctrls.GetSeats(rr, req)

			if rr.Code != tt.expectedStatus{
				t.Errorf("Wrong status code returned: got %d want %d ", rr.Code, tt.expectedStatus)
			}
		})
	}

}