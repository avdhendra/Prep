package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
	"github.com/gorilla/mux"
	"google.golang.org/grpc"
	"github.com/sony/gobreaker"
	"github.com/example/iot-fleet-platform/internal/common/config"
	"github.com/example/iot-fleet-platform/proto/auth"
	"github.com/example/iot-fleet-platform/proto/device"
)

type Gateway struct{
	auth authpb.AuthServiceClient
	dev  devicepb.DeviceServiceClient
	cbAuth *gobreaker.CircuitBreaker
	cbDev  *gobreaker.CircuitBreaker
}

func (g *Gateway) wrap[T any](cb *gobreaker.CircuitBreaker, fn func() (T, error)) (T, error) {
	res, err := cb.Execute(func() (any, error) { return fn() })
	if err != nil { var zero T; return zero, err }
	return res.(T), nil
}

func main() {
	cfg := config.FromEnv()

	ac, _ := grpc.Dial("localhost:50051", grpc.WithInsecure())
	dc, _ := grpc.Dial("localhost:50052", grpc.WithInsecure())
	g := &Gateway{
		auth: authpb.NewAuthServiceClient(ac),
		dev: devicepb.NewDeviceServiceClient(dc),
		cbAuth: gobreaker.NewCircuitBreaker(gobreaker.Settings{Name:"auth", Interval:60*time.Second, Timeout:5*time.Second}),
		cbDev:  gobreaker.NewCircuitBreaker(gobreaker.Settings{Name:"device", Interval:60*time.Second, Timeout:5*time.Second}),
	}

	r := mux.NewRouter()
	r.HandleFunc("/v1/login", func(w http.ResponseWriter, r *http.Request){
		var req struct{ Email, Password string }
		json.NewDecoder(r.Body).Decode(&req)
		resp, err := g.wrap(g.cbAuth, func() (*authpb.LoginResponse, error) {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second); defer cancel()
			return g.auth.Login(ctx, &authpb.LoginRequest{Email:req.Email, Password:req.Password})
		})
		if err != nil { http.Error(w, err.Error(), 502); return }
		json.NewEncoder(w).encode(resp)
	}).Methods("POST")

	r.HandleFunc("/v1/devices/{id}", func(w http.ResponseWriter, r *http.Request){
		id := mux.Vars(r)["id"]
		resp, err := g.wrap(g.cbDev, func() (*devicepb.GetDeviceResponse, error) {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second); defer cancel()
			return g.dev.GetDevice(ctx, &devicepb.GetDeviceRequest{Id: id})
		})
		if err != nil { http.Error(w, err.Error(), 502); return }
		json.NewEncoder(w).Encode(resp)
	}).Methods("GET")

	log.Println("api-gateway listening", cfg.APIHTTPAddr)
	log.Fatal(http.ListenAndServe(cfg.APIHTTPAddr, r))
}
