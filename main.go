package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"gorm.io/driver/postgres" // БД
	"gorm.io/gorm"

	"context" //Cache

	"github.com/redis/go-redis/v9"
)

var db *gorm.DB
var ctx = context.Background()
var rdb *redis.Client

type JSON struct {
	Message string `json:"message"`
}

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type Task struct {
	gorm.Model        //БД
	Title      string `json:"title"`
	Done       bool   `json:"done"`
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hi from Go-server")
}

func aboutHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusAccepted)
	fmt.Fprint(w, "About Go")
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusAccepted)
	fmt.Fprint(w, "ok")
}

func jsonHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusAccepted)

	message := JSON{Message: "from json"}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(message)
}

func getUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Don't allow", http.StatusMethodNotAllowed)
		return
	}

	var user User

	error := json.NewDecoder(r.Body).Decode(&user)

	if error != nil {
		http.Error(w, "Wrong JSON", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func getTasks(w http.ResponseWriter, r *http.Request) {
	//try to get cache
	cache, err := rdb.Get(ctx, "tasks_cache").Result()
	if err == nil {
		//we found cache, get data from him
		w.Header().Set("Content-type", "application/json")
		w.Write([]byte(cache))
		return
	}

	var tasks []Task

	db.Find(&tasks)

	tasksJson, _ := json.Marshal(tasks)
	//in Rediswith TTL 60 sec
	rdb.Set(ctx, "tasks_cache", tasksJson, 60*time.Second)

	w.Header().Set("Content-Type", "application/json")
	w.Write(tasksJson)
}

func createTasks(w http.ResponseWriter, r *http.Request) {
	var task Task

	json.NewDecoder(r.Body).Decode(&task)

	db.Create(&task)

	rdb.Del(ctx, "tasks_cache")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

func main() {
	// http.HandleFunc("/", helloHandler)
	// http.HandleFunc("/about", aboutHandler)
	// http.HandleFunc("/status", statusHandler)
	// http.HandleFunc("/json", jsonHandler)
	// http.HandleFunc("/user", getUserHandler)
	//БД
	dsn := "host=localhost user=go_user password=go_password dbname=todo_db port=5432 sslmode=disable"

	var err error
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("failed to connect to database")
	}
	db.AutoMigrate(&Task{})
	//

	//Cache
	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	//

	r := chi.NewRouter()

	r.Get("/chi", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(JSON{Message: "Hello from Chi"})
	})
	r.Get("/tasks", getTasks)
	r.Post("/task", createTasks)

	fmt.Println("Server started")
	errServer := http.ListenAndServeTLS(":8080", "cert.pem", "key.pem", r)

	if errServer != nil {
		fmt.Printf("Error HTTPS: ", errServer)
	}
}
