package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
)

// Data Model

type APIResponse struct{
	Users []User2 `json:"users"`
}

type User2 struct{
	ID    int `json:"id"`
	Name  string `json:"name"`
	Age   int `json:"age"`
	Scores Scores `json:"scores"`
}

type Scores struct{
	Math int `json:"math"`
	English int `json:"english"`

}

func main_api_request() {

	url:="https://api.example.com/data"

	resp,err:=http.Get(url)
	if err!=nil{
		log.Fatalf("Error making GET request: %v",err)
	}
	defer resp.Body.Close()

	if resp.StatusCode!=http.StatusOK{
		log.Fatalf("unexpected status code %d",resp.StatusCode)
	}
	
	var apiResp APIResponse

	if err:=json.NewDecoder(resp.Body).Decode(&apiResp);err!=nil{
		log.Fatalf("Error decoding JSON response: %v",err)
	}

	var filtered []User2

	for _, user := range apiResp.Users {
		if user.Age >= 18 {
			filtered = append(filtered, user)
		}
	}

	// Print filtered users or do something with them
	fmt.Printf("Filtered users: %+v\n", filtered)

	sort.Slice(filtered,func(i int,j int)bool{
		return filtered[i].Name<filtered[j].Name
	})

	


}