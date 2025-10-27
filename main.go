package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/redis/go-redis/v9"
)

// ctx adalah konteks dasar Go, digunakan untuk operasi redis
var ctx = context.Background()

// rdb adalah client redis global
var rdb *redis.Client

// initRedis menginisialisasi koneksi ke server redis
func InitRedis(addr string) {
	// membuat client baru dengan alamat yang diberikan
	rdb = redis.NewClient(&redis.Options{
		Addr: addr,
		Password: "",
		DB: 0, // menggunakan database default (0)
	})

	// test koneksi
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Gagal koneksi ke redis: %v", err)
	}
	log.Println("Koneksi Redis Berhasil")
}

func main() {
	// koneksi ke redis. kita menggunakan 'localhost:6379' sesuai konfig docker
	InitRedis("localhost:6379")

	router := mux.NewRouter()

	// mendaftarkan handler
	router.HandleFunc("/hit/{key}", HitHandler).Methods("POST")
	router.HandleFunc("/count/{key}", CounterHandler).Methods("GET")

	log.Println("Counter API running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}

// HitHandler menangani permintaan POST untuk menambah counter
func HitHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	key := vars["key"]

	if key == "" {
		http.Error(w, "Key is required", http.StatusBadRequest)
		return
	}

	// rdb.Incr(ctx, key): menambah nilai key sebesar 1
	// jika key belum ada, redis akan menganggapnya 0, lalu menambahkannya menjadi 1
	val, err := rdb.Incr(ctx, key).Result()
	if err != nil {
		log.Printf("Redis Error INCR: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": fmt.Sprintf("Counter for '%s' increment.", key),
		"new_value": val,
	})
}

func CounterHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	key := vars["key"]

	if key == "" {
		http.Error(w, "Key is required", http.StatusBadRequest)
		return
	}

	// rdb.Get(ctx, ley) mengambil nilai dari key
	val, err := rdb.Get(ctx, key).Int64()

	if err == redis.Nil {
		// redis.Nil berarti key tidak ditemukan
		val = 0
	} else if err != nil {
		log.Printf("Redis Error GET: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"key": key,
		"count": val,
	})
}