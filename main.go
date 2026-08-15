package main

import(
	"net/http"
	//"fmt"
	"log"
	"github.com/WDaily/event-ticketing/handler"
	"github.com/WDaily/event-ticketing/controls"
	dbSetup "github.com/WDaily/event-ticketing/database/db"
	dbRepository "github.com/WDaily/event-ticketing/database/repository"
	"github.com/WDaily/event-ticketing/database/external"
	//cache "github.com/WDaily/event-ticketing/database/cache"
	"github.com/WDaily/event-ticketing/routes"
)

func main(){ 
	r := routes.CreateRouter()

	url := "test.db"

	db, err := dbSetup.Open(url)
	if err != nil{
		log.Printf("database setup error: %s\n", err)
	}

	dbSetup.AutoMigrate(db)

	//r := cache.Client()

	//defer cache.Close(r)

	//cacheDatabase := cache.NewCache(r)


	//dbRepository.LoadEvent(db)

	eventDatabase := dbRepository.NewEventDb(db)

	seatDatabase := dbRepository.NewSeatDb(db)

	paymentDatabase := dbRepository.NewPaymentDb(db)

	receiptDatabase := dbRepository.NewReceiptDb(db)

	user := dbRepository.NewUserDb(db)

	p := payment.NewPaymentProcess()

	controlsInterface := controls.NewControls(eventDatabase,seatDatabase,paymentDatabase, receiptDatabase, user/*, cacheDatabase*/, p)

	handlerInterface := handler.NewHandlers(controlsInterface)

	routes.Routes(r,handlerInterface)

	log.Println("server starting")

	if err := http.ListenAndServe(":8080", routes.Cors(r)); err != nil{
		log.Printf("listen and serve error occurred: %s\n", err)
	}
}