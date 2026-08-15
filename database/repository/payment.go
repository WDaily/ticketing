package database

import(
	"gorm.io/gorm"
	"github.com/WDaily/ticketing/models"
)

type paymentDb struct{
	db *gorm.DB
}

func NewPaymentDb(db *gorm.DB) models.PaymentDatabase{
	return &paymentDb{db}
}

func (db * paymentDb) AddPayment(payment* models.Payment) error{
	err := db.db.Create(payment).Error

	if err != nil {
		return err
	}
	return nil
}