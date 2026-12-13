package gateway

import "net/http"
import "encoding/json"

const SERVICE_URL = "/healthz"

// This should be readable. It wasn't _very_ readable in given example.
func resp_is_service_alive(response_sink http.ResponseWriter, _ *http.Request) {
    response_sink.Header().Set("Content-Type", "application/json")
 
	// set contents
	response_sink.WriteHeader(http.StatusOK)
	status_json := map[string]string{"status": "ok"}
    
	// flush
	_ = json.NewEncoder(response_sink).Encode(status_json)
}

func NewMux() http.Handler {
    mux := http.NewServeMux()
    mux.HandleFunc(SERVICE_URL, resp_is_service_alive)
    return mux
}

