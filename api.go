package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sort"
)


type Product struct{
	ID				int 	`json:"id"`
	Name			string	`json:"name"`
	Category		string	`json:"category"`
	Price			int		`json:"price"` 
}

var products=[]Product{
	{1,"iPhone","mobile",80000},
	{2, "Samsung", "mobile", 50000},
	{3, "Dell", "laptop", 70000},
	{4, "HP", "laptop", 60000},
	{5, "OnePlus", "mobile", 35000},
}

func filterProducts(w http.ResponseWriter, r *http.Request){
	category:=r.URL.Query().Get("category")
	var result []Product

	for _, p:=range products{
		if p.Category==category{
			result=append(result, p)
		}

	}
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(result)
}


func sortProducts(w http.ResponseWriter,r *http.Request){
	order:=r.URL.Query().Get("order")
	result:=make([]Product,len(products))
	copy(result,products)
	sort.Slice(result,func(i,j int)bool{
		if order=="desc"{
			return result[i].Price>result[j].Price
		}
		return result[i].Price<result[j].Price
	})
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(result)
}


func createProduct(w http.ResponseWriter, r *http.Request){
	if r.Method!=http.MethodPost{
		http.Error(w,"Only Post method is allowed",http.StatusMethodNotAllowed)
		return
	}

	var product Product

	err:= json.NewDecoder(r.Body).Decode(&product)

	if err!=nil{
		http.Error(w,"Invalid JSON",http.StatusBadRequest)
		return 
	}

	products=append(products,product)

	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(product)
}




func main3(){
	http.HandleFunc("/products/filter", filterProducts)
	http.HandleFunc("/products/sort", sortProducts)
	http.HandleFunc("/products", createProduct)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080",nil))
}