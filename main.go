package main
import ("encoding/json"; "log"; "net/http"; "os"; "time")
type Capability struct { ID string `json:"id"`; Version string `json:"version"`; Status string `json:"status"` }
func handler() http.Handler {
 m:=http.NewServeMux()
 m.HandleFunc("/healthz",func(w http.ResponseWriter,_ *http.Request){w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(map[string]string{"status":"ok"})})
 m.HandleFunc("/v1/capabilities",func(w http.ResponseWriter,_ *http.Request){w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode([]Capability{{ID:"cloud.health",Version:"1.0.0",Status:"ready"}})})
 return m
}
func main(){addr:=os.Getenv("DREAMCO_ADDR");if addr==""{addr=":8080"};s:=&http.Server{Addr:addr,Handler:handler(),ReadHeaderTimeout:5*time.Second};log.Fatal(s.ListenAndServe())}
