package transports

import (
	"context"
	"fmt"

	pb "BlackoutC2Lite.linux/Core/Transports/proto/protoTransport"
	"google.golang.org/grpc"
	"BlackoutC2Lite.linux/Modules/Execution"
)

/*

func (UnimplementedCommandserviceServer) GetCommnand(context.Context, *CommandReq) (*CommandOutcome, error) {
	return nil, status.Error(codes.Unimplemented, "method GetCommnand not implemented")
}

*/
type server struct {
	pb.UnimplementedCommandserviceServer
}
func (s *server) İmplantService(context.Context, *pb.CommandReq)  (*pb.CommandOutcome, error){
	var outcome3 string
	outcome3, err := ExecService()
}

func ExecService(input string) (string, error){
	var outcome2 string
	outcome2, err := execution.CommandRun(input)
	if err != nil {
		return "", err
	}
	return outcome2, nil
}