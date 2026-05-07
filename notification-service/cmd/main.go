package main

import (
"fmt"
"net/http"
"log"
)

func main() {
http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {

port := "8088"
fmt.Printf("Starting notification-service on port %s\n", port)
if err := http.ListenAndServe(":"+port, nil); err != nil {
%v", err)
}
}
