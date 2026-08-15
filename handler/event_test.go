
package handler

import(
	"testing"
	"net/http"
	"net/http/httptest"
	"strings"
	"errors"

	"github.com/WDaily/ticketing/models"
	"github.com/WDaily/ticketing/controls"
)

type mockInterface struct{
	controls.ControlsInterface
	CreateEventFunc 	func(event*models.Event) error
	FindEventsFunc 		func(route string, date string) ([]models.Event, error)
	CustomEventFunc		func(eventId uint) (models.CustomEvent, error)
	EventsFunc 			func() ([]models.Event,error)
}

func (m*mockInterface) CreateEvent(user *models.Event) error{
	return m.CreateEventFunc(user)
}

func (m*mockInterface) FindEvents(route string, date string) ([]models.Event, error){
	return m.FindEventsFunc(route, date)
}

func (m*mockInterface) CustomEvent(eventId uint) (models.CustomEvent, error){
	return m.CustomEventFunc(eventId)
}

func (m*mockInterface) Events() ([]models.Event,error){
	return m.EventsFunc()
}

func TestCreateEvent(t *testing.T){

	eventRequest := `{
		"name": "Event A", 
		"organiser": "event organisers", 
		"date": "07-05-2026", 
		"time": "11:24",
		"capacity": 45,
		"amount": 1700
	}`

	//expectedResponse :=`{"ID": 0,"name":"Event A","organiser":"event organisers","date":"07-05-2026","time":"11:24","capacity":45,"amount":1700}`

	cases := []struct{
		name 			string 
		request 		string
		behaviour 		func(event *models.Event) error 
		expectedStatus 	int
	}{
		{
			name: "success",
			request:eventRequest, 
			behaviour: func(event *models.Event) error{
				event.ID = 0
				return nil
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Database error",
			request:eventRequest, 
			behaviour: func(event *models.Event) error{
				
				return errors.New("database error occurred")
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:"Format",
			request:"Invalid format", 
			behaviour: nil,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range cases{
		t.Run(tt.name, func(t *testing.T){

			mockControls := &mockInterface{CreateEventFunc: tt.behaviour}
			//mockBehavior(mockControls)

			ctrls := NewHandlers(mockControls)

			/*body,err := json.Marshal(eventRequest)
			if err != nil{
				t.Errorf("Error occured: %v", err)
			}*/
			//asert.NoError(t, err)

			req, err := http.NewRequest("POST", "/event", strings.NewReader(tt.request))

			if err != nil{
				t.Errorf("Error occured: %v", err)
			}

			req.Header.Set("Content-Type", "application/json")

			//require.NoError(t, err)

			rr := httptest.NewRecorder()

			//handlerFunc := http.HandlerFunc(ctrls.CreateEvent)
			//handlerFunc.ServeHTTP(rr, req)

			ctrls.CreateEvent(rr, req)

			/*respBody, err := io.ReadAll(rr.Body)

			if err != nil{
				t.Errorf("Error occured: %v", err)
			}*/

			if rr.Code != tt.expectedStatus{
				t.Errorf("Wrong status code returned: got %d want %d", rr.Code, tt.expectedStatus)
			}

			/*if  string(respBody) != expectedResponse{
				t.Errorf("Wrong response body returned: got %v want %v", string(respBody), expectedResponse)
			}*/
		})
	}

}

func TestFindEvents(t *testing.T){

	/*expectedResponse := `{
		"name": "Event A", 
		"organiser": "event organisers", 
		"date": "07-05-2026", 
		"time": "11:24",
		"capacity": 45,
		"amount": 1700
	}`*/

	cases := []struct{
		name 			string 
		//request 		string
		behaviour 		func(name string, date string) ([]models.Event, error)
		expectedStatus 	int
	}{
		{
			name: "success",
			//request:eventRequest, 
			behaviour: func(name string, date string) ([]models.Event, error){

				return []models.Event{}, nil
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Database error on find events",
			//request:eventRequest, 
			behaviour: func(name string, date string) ([]models.Event, error){
				
				return []models.Event{}, errors.New("database error occurred")
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range cases{
		t.Run(tt.name, func(t *testing.T){

			mockControls := &mockInterface{FindEventsFunc: tt.behaviour}
			ctrls := NewHandlers(mockControls)

			req, err := http.NewRequest("GET", "/eventS/eventA/07-05-2026", nil)

			if err != nil{
				t.Errorf("Error occured: %v", err)
			}

			//req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			ctrls.FindEvents(rr, req)

			if rr.Code != tt.expectedStatus{
				t.Errorf("Wrong status code returned: got %d want %d", rr.Code, tt.expectedStatus)
			}
		})
	}

}

func TestCustomEvent(t *testing.T){

	cases := []struct{
		name 			string 
		requestValue 	string
		behaviour 		func(eventId uint) (models.CustomEvent, error) 
		expectedStatus 	int
	}{
		{
			name: "success",
			requestValue:"1" , 
			behaviour: func(eventId uint) (models.CustomEvent, error){
				
				return models.CustomEvent{}, nil
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Database error ",
			requestValue:"1",
			behaviour: func(eventId uint) (models.CustomEvent, error){
				
				return models.CustomEvent{}, errors.New("database error occurred")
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

			mockControls := &mockInterface{CustomEventFunc: tt.behaviour}
			ctrls := NewHandlers(mockControls)

			req, err := http.NewRequest("GET", "event/"+tt.requestValue, nil)

			if err != nil{
				t.Errorf("Error occured: %v", err)
			}

			req.SetPathValue("eventId", tt.requestValue)
			rr := httptest.NewRecorder()

			ctrls.CustomEvent(rr, req)

			/*respBody, err := io.ReadAll(rr.Body)

			if err != nil{
				t.Errorf("Error occured: %v", err)
			}*/

			if rr.Code != tt.expectedStatus{
				t.Errorf("Wrong status code returned: got %d want %d", rr.Code, tt.expectedStatus)
			}
		})
	}

}

func TestGetEvents(t *testing.T){

	cases := []struct{
		name 			string 
		//request 		string
		behaviour 		func() ([]models.Event,error) 
		expectedStatus 	int
	}{
		{
			name: "success",
			//request:eventRequest, 
			behaviour: func() ([]models.Event,error){
				
				return []models.Event{}, nil
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Database error",
			//request:eventRequest, 
			behaviour: func() ([]models.Event,error){
				
				return []models.Event{}, errors.New("database error occurred")
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range cases{
		t.Run(tt.name, func(t *testing.T){

			mockControls := &mockInterface{EventsFunc: tt.behaviour}
			ctrls := NewHandlers(mockControls)

			req, err := http.NewRequest("GET", "/events", nil)

			if err != nil{
				t.Errorf("Error occured: %v", err)
			}

			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			ctrls.GetEvents(rr, req)

			if rr.Code != tt.expectedStatus{
				t.Errorf("Wrong status code returned: got %d want %d", rr.Code, tt.expectedStatus)
			}
		})
	}
}