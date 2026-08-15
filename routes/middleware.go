package routes 

import(
	"net/http"

    "github.com/WDaily/ticketing/handler"
	"github.com/WDaily/ticketing/util"
)

func Cors(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin","http://localhost:5173")
        w.Header().Set("Access-Control-Allow-Credentials","true")
        w.Header().Set("Access-Control-Allow-Methods","GET, POST, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers","Content-Type, Authorization")

        if r.Method == http.MethodOptions{
            return
        }
        next.ServeHTTP(w, r)
    })
}

func Validate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if  err := util.ValidateToken(r); err != nil{
        	handler.Unauthorized(w, err)
            return
        }
        next.ServeHTTP(w, r)
    })
}