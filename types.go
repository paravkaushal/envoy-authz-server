package main

type CheckResponse struct {
	Status struct {
		Code int `json:"code"`
	} `json:"status"`
}


type GeoIPResponse struct {
	Country string `json:"country"`
	Status  string `json:"status"`
	Message string `json:"message"`
}
