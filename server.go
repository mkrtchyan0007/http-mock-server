package httpmock

import (
	"fmt"
	"net/http"
)

// Start запускает HTTP-сервер на указанном порту
func Start(port int) {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello from http-mock-server!")
	})

	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("Server running on %s\n", addr)
	http.ListenAndServe(addr, nil)
}
