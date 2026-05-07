package main

import (
"fmt"
"net/http"
"log"
)

func main() {
http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {

port := "8087"
fmt.Printf("Starting admin-service on port %s\n", port)
if err := http.ListenAndServe(":"+port, nil); err != nil {
%v", err)
}
}
