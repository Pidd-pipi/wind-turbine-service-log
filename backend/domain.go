package main

type ServiceLog struct {
	ID         string `json:"id"`
	Turbine    string `json:"turbine"`
	Finding    string `json:"finding"`
	Severity   string `json:"severity"`
	Status     string `json:"status"`
	ServicedAt string `json:"servicedAt"`
}

type StatusChange struct {
	Status string `json:"status"`
}
