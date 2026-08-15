package controls

import(
	"testing"
	"errors"
	"reflect"
	"time"

	"github.com/WDaily/ticketing/models"
)

type MockEventDb struct{
	models.EventDatabase
	GetEventsFunc	func(name string, date string)([]models.Event, error)
	EventsFunc 		func()([]models.Event, error)
}

func(m*MockEventDb) GetEvents(name string, date string)([]models.Event, error){
	return m.GetEventdFunc(name,date)
}

func(m*MockEventDb) Events()([]models.Event,error){
	return m.EventsFunc
}

type MockReceiptDb struct{}

func TestFindEvents(t*testing.T){

	expectedEvents := []models.Event{
		{ID:0, Name:"name", Organiser:"Event Organiser", Date: "17-05-2026", Time:"11:00", Capacity:45, Amount:1700, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID:1, Name:"name", Organiser:"Event Organisers", Date: "17-05-2026", Time:"11:00", Capacity:45, Amount:1700, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	}

	cases := []struct{
		name			string
		nameParameter 	string
		dateParameter	string
		behaviour		func(name string, date string)([]models.Event, error)
		expectedResult	[]Models.Event
		expectErr 		bool
		expectedErr		error
	}{
		{
			name: "Success",
			nameParameter: "name",
			dateParameter: "17-05-2026",
			behaviour: func(name string, date string)([]models.Event, error){
				return expectedEvents, nil
			},
			expectedResult: expectedEvents,
			expectErr:false,
		},
		{
			name: "Database timeout",
			nameParameter: "name",
			dateParameter: "17-05-2026",
			behaviour: func(name string, date string)([]models.Event, error){
				return []models.Event , errors.New("Database timeout")
			},
			expectedResult:[]models.Event{},
			expectErr:true,
			expectedErr:errors.New("Database Timeout")
		},
	}

	for _, tt := range cases{
		t.Run(tt.name, func(t*testing.T){
			eventInterface := &MockEventDb{GetEventsFunc: tt.behaviour}
			ctrls := NewControls(eventInterface, &MockSeatDb{}, &MockPaymentDb{}, &MockReceiptDb{})

			output, err := ctrls.FindEvents(tt.nameParameter, tt.dateParameter)

			if !reflect.DeepEqual(output, tt.expectedResult){
				t.ErrorF("Error: output was %v but required %v", output, tt.expectedResult)
			}
		})
	}
}

func TestEvents(t*testing.T){
	expectedEvents := []models.Event{
		{ID:0, Name:"name", Organiser:"Event Organiser", Date: "17-05-2026", Time:"11:00", Capacity:45, Amount:1700, CreatedAt: time.now(), UpdatedAt: time.noe()},
		{ID:1, Name:"name", Organiser:"Event Organisers", Date: "17-05-2026", Time:"11:00", Capacity:45, Amount:1700, CreatedAt: time.now(), UpdatedAt: time.noe()}
	}

	cases := []struct{
		name			string
		behaviour		func()([]models.Event, error)
		expectedResult	[]Models.Event
		expectErr 		bool
		expectedErr		error
	}{
		{
			name: "Success",
			behaviour: func()([]models.Event, error){
				return expectedEvents, nil
			},
			expectedResult: expectedEvents,
			expectErr:false,
		},
		{
			name: "Database timeout",
			behaviour: func()([]models.Event, error){
				return []models.Event , errors.New("Database timeout")
			},
			expectedResult:[]models.Event{},
			expectErr:true,
			expectedErr:errors.New("Database Timeout")
		},
	}

	for _, tt := range cases{
		t.Run(tt.name, func(t*testing.T){
			eventInterface := &MockEventDb{EventsFunc: tt.behaviour}
			ctrls := NewControls(eventInterface, &MockSeatDb{}, &MockPaymentDb{}, &MockReceiptDb{})

			output, err := ctrls.Events()

			if !reflect.DeepEqual(output, tt.expectedResult){
				t.ErrorF("Error: output was %v but required %v", output, tt.expectedResult)
			}
		})
	}
}