package main

import (
	"context"
	"log"
	"net"
	"time"
	"github.com/gofrs/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"github.com/example/iot-fleet-platform/internal/common/config"
	"github.com/example/iot-fleet-platform/internal/common/db"
	"github.com/example/iot-fleet-platform/internal/auth"
	"github.com/example/iot-fleet-platform/proto/auth"
)

type server struct{ repo auth.Repository; authpb.UnimplementedAuthServiceServer }

func (s *server) Login(ctx context.Context, r *authpb.LoginRequest) (*authpb.LoginResponse, error) {
	// TODO: check password; demo issues JWT-like stub
	_ = r
	return &authpb.LoginResponse{Access_token: "stub", Refresh_token: "stub"}, nil
}

func (s *server) Validate(ctx context.Context, r *authpb.ValidateRequest) (*authpb.ValidateResponse, error) {
	return &authpb.ValidateResponse{User_id: "user-1", Tenant_id: "tenant-1", Valid: true}, nil
}

func main() {
	cfg := config.FromEnv()
	ctx := context.Background()
	pool := db.MustPool(ctx, cfg.PGHost, cfg.PGPort, cfg.PGUser, cfg.PGPass, cfg.PGDB)
	repo := auth.NewPGRepo(pool)

	lis, err := net.Listen("tcp", ":50051")
	if err != nil { log.Fatal(err) }
	g := grpc.NewServer()
	authpb.RegisterAuthServiceServer(g, &server{repo: repo})

	log.Println("auth service listening :50051")
	log.Fatal(g.Serve(lis))
	_ = time.Now()
	_, _ = uuid.NewV4(), pgxpool.Config{}
}
