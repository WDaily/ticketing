package payment

import(
	"github.com/WDaily/ticketing/models"
)

type payment struct{
	reference string
}

func NewPaymentProcess() models.PaymentService{
	return &payment{reference:"payment"}
}

func (p * payment) Process(amount uint, number uint) (string, error){
	return p.reference, nil
}