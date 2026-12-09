package httpapi
import("context";"encoding/json";"net/http";"time";"github.com/linkshare33029-arch/Link-Share/go/internal/store")
type Server struct{s *store.Store}
func New(s *store.Store)*Server{return &Server{s:s}}
func(s *Server)Handler()http.Handler{m:=http.NewServeMux();m.HandleFunc("GET /livez",func(w http.ResponseWriter,r *http.Request){write(w,200,map[string]string{"status":"alive"})});m.HandleFunc("GET /",s.ready);m.HandleFunc("GET /health",s.ready);m.HandleFunc("GET /readyz",s.ready);return m}
func(s *Server)ready(w http.ResponseWriter,r *http.Request){c,x:=context.WithTimeout(r.Context(),3*time.Second);defer x();if e:=s.s.Ping(c);e!=nil{write(w,503,map[string]string{"status":"degraded","database":"disconnected"});return};write(w,200,map[string]string{"status":"ok","database":"connected"})}
func write(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json");w.WriteHeader(status);_=json.NewEncoder(w).Encode(v)}
