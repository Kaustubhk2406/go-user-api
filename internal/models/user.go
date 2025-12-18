package models

import "time"

// UserResponse defines how the data looks when sent to the API
type UserResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"`
	Age  int    `json:"age"`
}

// CalculateAge performs the dynamic calculation required by the assignment
func CalculateAge(dob time.Time) int {
	now := time.Now()
	years := now.Year() - dob.Year()
	
	// Adjust if the birthday hasn't happened yet this year
	if now.YearDay() < dob.YearDay() {
		years--
	}
	return years
}