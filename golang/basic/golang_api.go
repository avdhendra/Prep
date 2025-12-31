package main

import (
	"net/http"
)

type User struct{
	Name string `json:"name"`
	Email string `json:"email"`
	Age int `json:"age"`
	Color string `json:"color"`

}

var mu= &sync.Mutex{}
var users=[]User{
	{Name: "Alice", Email: "Alice@example.com", Age: 30, Color: "Blue"},
	{Name: "Bob", Email: "Bob@example.com", Age: 25, Color: "Green"},
	{Name: "Charlie", Email: "Charlie@example.com", Age: 35, Color: "Red"},
}

func API_MAIN(){
	r:=chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Timeout(60*time.Second))

	r.Get("/users/filter",handleFilterUsers)
	r.Get("/users/sort",handleSortUsers)

	r.Post("/users", handleAddUser)         // add
	r.Put("/users/{name}", handleUpdateUser) // update

	serv:=&http.Server{
		Addr: ":8080",
		Handler: r,
		ReadTimeout: 10*time.Second,
		WriteTimeout: 10*time.Second,
		IdleTimeout: 120*time.Second,
	}

     //start the server in a goroutine
	go func(){
		log.Printf("Listening on %s",serv.Addr)

		if err:=serv.ListenAndServe();err!=nil && !errors.Is(err,http.ErrServerClosed){
			log.Fatalf("Could not listen on %s: %v\n",serv.Addr,err)
		}

	}()
	//graceful shutdown
	stop:=make(chan os.Signal,1)
	signal.Notify(stop,syscall.SIGINT,syscall.SIGTERM)
	<-stop
	log.Println("Shutting down server...")
	ctx, cancel:=context.WithTimeout(context.Background(),15*time.Second)
	defer cancel()
	if err:=serv.Shutdown(ctx);err!=nil{
		log.Printf("Server forced to shutdown: %v",err)
		if err:=serv.Close();err!=nil{
			log.Printf("Could not close server: %v",err)
		}
	}
}



func parseOptionalInt(value string)(*int,error){
	if value==""{
		return nil,nil
	}
	intValue,err:=strconv.Atoi(value)
	if err!=nil{
		return nil,err
	}
	return &intValue,nil
}



type AddUserRequest struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Color string `json:"color"`
}

func handleAddUser(w http.ResponseWriter, r *http.Request) {
	var req AddUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Color = strings.TrimSpace(req.Color)

	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	if req.Age < 0 {
		writeError(w, http.StatusBadRequest, "age must be >= 0")
		return
	}
	if req.Color == "" {
		writeError(w, http.StatusBadRequest, "color is required")
		return
	}

	mu.Lock()
	defer mu.Unlock()

	// reject duplicates
	for _, u := range users {
		if strings.EqualFold(u.Name, req.Name) {
			writeError(w, http.StatusConflict, "user already exists")
			return
		}
	}

	newUser := User{Name: req.Name, Age: req.Age, Color: req.Color}
	users = append(users, newUser)

	writeJSON(w, http.StatusCreated, newUser)
}

// ---------- UPDATE: PUT /users/{name} ----------

type UpdateUserRequest struct {
	Age   *int   `json:"age,omitempty"`   // optional field
	Color string `json:"color,omitempty"` // optional field
}

func handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	nameParam := strings.TrimSpace(chi.URLParam(r, "name"))
	if nameParam == "" {
		writeError(w, http.StatusBadRequest, "name param is required")
		return
	}

	var req UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	req.Color = strings.TrimSpace(req.Color)
	if req.Age != nil && *req.Age < 0 {
		writeError(w, http.StatusBadRequest, "age must be >= 0")
		return
	}

	mu.Lock()
	defer mu.Unlock()

	for i := range users {
		if strings.EqualFold(users[i].Name, nameParam) {
			// partial update
			if req.Age != nil {
				users[i].Age = *req.Age
			}
			if req.Color != "" {
				users[i].Color = req.Color
			}
			writeJSON(w, http.StatusOK, users[i])
			return
		}
	}

	writeError(w, http.StatusNotFound, "user not found")
}




func handleFilterUsers(w http.ResponseWriter,r *http.Request){
	q:=r.URL.Query()
	nameQ:=strings.TrimSpace(q.Get("name"))
	colorQ:=strings.TrimSpace(q.Get("color"))
	minAgeQ,err:=parseOptionalInt(q.Get("min_age"))
	if err!=nil{
		writeError(w,http.StatusBadRequest,"min_age must be an integer")
		return
	}
	maxAgeQ,err:=parseOptionalInt(q.Get("max_age"))
	if err!=nil{
		writeError(w,http.StatusBadRequest,"max_age must be an integer")
		return
	}
	filtered:=make([]User,0,len(users))
	for_,user:=range users{
		if nameQ!="" && !strings.Contains(strings.ToLower(user.Name),strings.ToLower(nameQ)){
			continue
		}
		if colorQ!="" && strings.ToLower(user.Color)!=strings.ToLower(colorQ){
			continue
		}
		if minAgeQ!=nil && user.Age<*minAgeQ{
			continue
		}
		if maxAgeQ!=nil && user.Age>*maxAgeQ{
			continue
		}
		filtered=append(filtered,user)
	}

	writeJSON(w,http.StatusOK,filtered)
}

func handleSortUsers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	field := strings.ToLower(strings.TrimSpace(q.Get("field")))
	order := strings.ToLower(strings.TrimSpace(q.Get("order")))

	if field == "" {
		field = "age"
	}
	if order == "" {
		order = "asc"
	}
	if order != "asc" && order != "desc" {
		writeError(w, http.StatusBadRequest, "order must be 'asc' or 'desc'")
		return
	}
	if field != "age" && field != "name" && field != "color" {
		writeError(w, http.StatusBadRequest, "field must be one of: age, name, color")
		return
	}

	// copy so we don't mutate the global store
	sortedUsers := make([]User, len(users))
	copy(sortedUsers, users)

	less := func(i, j int) bool { return false }
	switch field {
	case "age":
		less = func(i, j int) bool { return sortedUsers[i].Age < sortedUsers[j].Age }
	case "name":
		less = func(i, j int) bool {
			return strings.ToLower(sortedUsers[i].Name) < strings.ToLower(sortedUsers[j].Name)
		}
	case "color":
		less = func(i, j int) bool {
			return strings.ToLower(sortedUsers[i].Color) < strings.ToLower(sortedUsers[j].Color)
		}
	}

	sort.SliceStable(sortedUsers, func(i, j int) bool {
		if order == "asc" {
			return less(i, j)
		}
		return !less(i, j)
	})

	writeJSON(w, http.StatusOK, sortedUsers)
}



func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}


func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}