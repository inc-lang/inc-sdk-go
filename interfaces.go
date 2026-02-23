package incsdk

import (
	"context"

	pb "github.com/inc-lang/inc-protocol"
)

// Handler is an interface that the InCell must implement.
type Handler interface {
	// HandleStateless - processing a stateless call (call php { ... }).
	//
	// req - input data (code, variables).
	// Returns: response (ExecutionResponse) and errors.
	HandleStateless(ctx context.Context, req *pb.ExecutionRequest) (*pb.ExecutionResponse, error)

	HandleStateful(stream pb.Bridge_CallStatefulServer) error
}
