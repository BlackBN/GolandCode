package main

import (
	"net/http"
)

func main() {
	http.ListenAndServe("0.0.0.0:6060", nil)
}
