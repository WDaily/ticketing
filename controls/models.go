package controls

import(
	//"context"
	"github.com/WDaily/ticketing/models"
)

type ControlsInterface interface{
	CreateEvent(event models.Event) error
	FindEvents(/*ctx context.Context,*/ route string, date string) ([]models.Event, error)
	CustomEvent(eventId uint) (models.Event, error)
	Events(/*ctx context.Context*/) ([]models.Event,error)

	UserEvents(userId uint) ([]models.Event, error)
	UserTickets(eventId uint) ([]models.Section, error)

	CreateSeat(seat []models.Seat) (string, error)
	GetSeats(/*ctx context.Context, */eventId uint) ([]models.Seat, error)

	Payment(seatIds []uint, payment *models.Payment) error

	GetReceipt(eventId uint, paymentId uint) ([]models.Receipt, error)

	CreateAccount(u models.User) error
	Login(u models.User) (models.User, error)
}

type Controls struct{
	EventDatabase models.EventDatabase
	SeatDatabase models.SeatDatabase
	PaymentDatabase models.PaymentDatabase
	ReceiptDatabase models.ReceiptDatabase
	UserDatabase models.UserDatabase
	PaymentService models.PaymentService
	//Cache models.CacheDatabase
}

func NewControls(event models.EventDatabase, seat models.SeatDatabase, payment models.PaymentDatabase, receipt models.ReceiptDatabase, u models.UserDatabase/*, cache models.CacheDatabase*/, s models.PaymentService) ControlsInterface{
	return &Controls{
		EventDatabase: event,
		SeatDatabase: seat,
		PaymentDatabase: payment,
		ReceiptDatabase: receipt,
		UserDatabase: u,
		//Cache: cache,
		PaymentService: s,
	}
}

