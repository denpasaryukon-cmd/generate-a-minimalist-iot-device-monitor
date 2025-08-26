package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

type Device struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Status string `json:"status"`
}

var devices = []Device{
	{ID: "dev1", Name: "Device 1", Status: "online"},
	{ID: "dev2", Name: "Device 2", Status: "offline"},
	{ID: "dev3", Name: "Device 3", Status: "online"},
}

func getDevices(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(devices)
}

func getDevice(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	for _, device := range devices {
		if device.ID == params["id"] {
			json.NewEncoder(w).Encode(device)
			return
		}
	}
	json.NewEncoder(w).Encode(&Device{})
}

func updateDeviceStatus(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	for index, device := range devices {
		if device.ID == params["id"] {
			_ = json.NewDecoder(r.Body).Decode(&device)
			devices[index] = device
			json.NewEncoder(w).Encode(device)
			return
		}
	}
	json.NewEncoder(w).Encode(&Device{})
}

func main() {
	router := mux.NewRouter()

	router.HandleFunc("/devices", getDevices).Methods("GET")
	router.HandleFunc("/devices/{id}", getDevice).Methods("GET")
	router.HandleFunc("/devices/{id}", updateDeviceStatus).Methods("PATCH")

	fmt.Println("Starting server at port 8000")
	log.Fatal(http.ListenAndServe(":8000", router))
}