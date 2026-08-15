package handler

import(
	"log"
	"fmt"
	"net/http"
	"encoding/json"
)

type response struct{
	status int
	data interface{}
}

func (res *response) output(w http.ResponseWriter){
	if res.status != 200{
		log.Println(res.data)
	}
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(res.status)
	fmt.Println(res.status)

	if err := json.NewEncoder(w).Encode(res.data); err != nil{ 
		fmt.Println("Error occured during output: ", err)
	}
	//return
}

func responseStruct(status int, data interface{}) *response{
	return &response{status:status,data:data}
}

func StatusOk(w http.ResponseWriter, data interface{}){
	responseStruct(http.StatusOK,data).output(w)
}

func BadRequest(w http.ResponseWriter, err error){
	newData := map[string]interface{}{"error":err.Error()}
	responseStruct(http.StatusBadRequest,newData).output(w)
}

func InternalServerErr(w http.ResponseWriter,err error){
	newData:= map[string]interface{}{"error":err.Error()}
	responseStruct(http.StatusInternalServerError,newData).output(w)
}

func Unauthorized(w http.ResponseWriter, err error){
	newData := map[string]interface{}{"error": err.Error()}
	responseStruct(http.StatusUnauthorized, newData).output(w)
}

func ChangeFormat(r* http.Request, data interface{}) error{
	if err := json.NewDecoder(r.Body).Decode(data); err != nil{
		//fmt.Println("Error occured while changing format: ", err)
		return err
	}
	return nil
}