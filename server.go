package incsdk

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	pb "github.com/inc-lang/inc-protocol"
	"google.golang.org/grpc"
)

// Server - gRPC wrapper.
type Server struct {
	pb.UnimplementedBridgeServer         // Necessary part of gRPC (compatibility stub)
	handler                      Handler // Implementation of Cell (for example, PHP runner)
}

// CallStateless - method that gRPC will call when a stateless request arrives.
func (s *Server) CallStateless(ctx context.Context, req *pb.ExecutionRequest) (*pb.ExecutionResponse, error) {
	return s.handler.HandleStateless(ctx, req)
}

// CallStateful - method that gRPC will call when a stateful request arrives.
func (s *Server) CallStateful(stream pb.Bridge_CallStatefulServer) error {
	return s.handler.HandleStateful(stream)
}

func StartUnix(socketPath string, handler Handler) error {
	if _, err := os.Stat(socketPath); err == nil {
		if err := os.Remove(socketPath); err != nil {
			return fmt.Errorf("failed to remove existing socket: %w", err)
		}
	}

	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		return fmt.Errorf("failed to listen on socket %s: %w", socketPath, err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterBridgeServer(grpcServer, &Server{handler: handler})

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
		<-sigCh
		fmt.Println("\nStopping Inc Server...")
		grpcServer.GracefulStop()
	}()

	fmt.Printf("Inc Cell started. Listening on %s\n", socketPath)

	return grpcServer.Serve(listener)
}

func StartTCP(addr string, handler Handler) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s %s: %w", "tcp", addr, err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterBridgeServer(grpcServer, &Server{handler: handler})

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
		<-sigCh
		fmt.Println("\nStopping Inc Server...")
		grpcServer.GracefulStop()
	}()

	fmt.Printf("Inc Cell started. Listening on %s (%s)\n", addr, "tcp")
	return grpcServer.Serve(listener)
}
