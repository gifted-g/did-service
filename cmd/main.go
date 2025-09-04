
package main

import (
    "encoding/json"
    "net/http"
    "log"
)

func main() {
    http.HandleFunc("/resolve", func(w http.ResponseWriter, r *http.Request) {
        id := r.URL.Query().Get("id")
        resp := map[string]string{"id": id, "status": "active", "controller": "did:sol:example"}
        json.NewEncoder(w).Encode(resp)
    })
    log.Println("DID service running on :8080")
    http.ListenAndServe(":8080", nil)
}
