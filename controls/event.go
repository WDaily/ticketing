package controls

import(
	"github.com/WDaily/ticketing/models"
) 

func (c* Controls) CreateEvent(event models.Event) error{

	sections := event.Section
	event.Section = []models.Section{}

	if err := c.EventDatabase.AddEvent(&event); err != nil{
		return err
	}

	for _, t := range sections{
		t.EventID = event.ID 
		if err := c.EventDatabase.CreateSection(t); err != nil{
			return err
		}
	}

	return nil
}

func(c*Controls) FindEvents(/*ctx context.Context, */name string, date string) ([]models.Event, error){

	/*var cacheEvents []models.Event

	key := fmt.Sprintf("Cache Event: %s,%s",name,date)

	present, err := c.Cache.Get(ctx, key, &cacheEvents)

	if present{
		return cacheEvents, nil
	}

	if err != nil{
		return []models.Event{}, err
	}*/

	events, err := c.EventDatabase.GetEvents(name,date)

	if err != nil{
		return []models.Event{},err
	}

	/*if err := c.Cache.Set(ctx, key, events); err != nil{
		return []models.Seat{}, err
	}*/

	return events,nil
}

func(c*Controls) CustomEvent(eventId uint) (models.Event,error){
	event, err := c.EventDatabase.CustomEvent(eventId)

	if err != nil{
		return models.Event{}, err
	}
	return event, nil
}

func (c*Controls) Events(/*ctx context.Context*/) ([]models.Event,error){
	/*var cacheEvents []models.Event

	key := fmt.Sprintf("Cache Event: %s,%s","events","EveryEvent")

	present, err := c.Cache.Get(ctx, key, &cacheEvents)

	if present{
		return cacheEvents, nil
	}

	if err != nil{
		return []models.Event{}, err
	}*/

	events, err := c.EventDatabase.Events()

	if err != nil {
		return []models.Event{}, err
	}

	/*if err := c.Cache.Set(ctx, key, events); err != nil{
		return []models.Seat{}, err
	}*/

	return events, nil
}

func(c *Controls) UserEvents(userId uint) ([]models.Event, error){
	events, err := c.EventDatabase.UserEvents(userId)
	if err != nil{
		return []models.Event{}, err
	}

	return events, nil
}

func(c *Controls) UserTickets(eventId uint) ([]models.Section, error){
	events, err := c.EventDatabase.UserTickets(eventId)
	if err != nil{
		return []models.Section{}, err
	}

	return events, nil
}