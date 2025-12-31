package main

import (
	"context"
	"log"
	"net"
	"github.com/example/iot-fleet-platform/internal/common/config"
	"github.com/example/iot-fleet-platform/internal/common/db"
	"github.com/example/iot-fleet-platform/internal/device"
	"github.com/example/iot-fleet-platform/proto/device"
	"google.golang.org/grpc"
)

type server struct{ repo device.Repository; devicepb.UnimplementedDeviceServiceServer }

func (s *server) GetDevice(ctx context.Context, r *devicepb.GetDeviceRequest) (*devicepb.GetDeviceResponse, error) {
	d, err := s.repo.Get(ctx, r.GetId())
	if err != nil { return nil, err }
	return &devicepb.GetDeviceResponse{Device: &devicepb.Device{Id:d.ID, Model:d.Model, FleetId:d.FleetID, Status:d.Status}}, nil
}

func main() {
	cfg := config.FromEnv()
	pool := db.MustPool(context.Background(), cfg.PGHost, cfg.PGPort, cfg.PGUser, cfg.PGPass, cfg.PGDB)
	repo := device.NewPGRepo(pool)
	lis, _ := net.Listen("tcp", ":50052")
	g := grpc.NewServer()
	devicepb.RegisterDeviceServiceServer(g, &server{repo: repo})
	log.Println("device-registry listening :50052")
	log.Fatal(g.Serve(lis))
}
