package main

import (
"fmt"
"net/http"
"log"
)

func main() {
http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {

port := "8084"
fmt.Printf("Starting hedge-engine on port %s\n", port)
if err := http.ListenAndServe(":"+port, nil); err != nil {
%v", err)
}
}
