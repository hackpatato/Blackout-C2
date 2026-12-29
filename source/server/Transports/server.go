package transports

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"

	pb "BlackoutServer/Transports/pb"

	"github.com/spiffe/go-spiffe/v2/spiffeid"
	"github.com/spiffe/go-spiffe/v2/spiffetls/tlsconfig"
	"github.com/spiffe/go-spiffe/v2/workloadapi"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

const (
	socketPath = "unix:///tmp/agent.sock"
	clientIDStr = "spiffe://example.org/client"
	listenAddr  = ":50051"
)

type server struct {
	pb.UnimplementedMessengerServer
}

func (s *server) Communicate(stream pb.Messenger_CommunicateServer) error {
	log.Println("client connected")

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("c2> ")
		line, err := reader.ReadString('\n')
		if err != nil { // io.EOF — stdin kapandı
			return nil
		}

		cmd := strings.TrimSpace(line)
		if cmd == "" {
			continue
		}
		if cmd == "exit" || cmd == "quit" {
			log.Println("exit")
			return nil
		}

		
		if err := stream.Send(&pb.Message{Content: cmd}); err != nil {
			return fmt.Errorf("send err (%s): %w", cmd, err)
		}

		// Çıktıyı bekle
		resp, err := stream.Recv()
		if err == io.EOF {
			
			log.Println("agent err")
			return nil
		}
		if err != nil {
			return fmt.Errorf("recv err: %w", err)
		}
		fmt.Printf("%s\n", resp.GetContent())
	}
}



func Run(ctx context.Context) error {
	source, err := workloadapi.NewX509Source(ctx,
		workloadapi.WithClientOptions(workloadapi.WithAddr(socketPath)),
	)
	if err != nil {
		return fmt.Errorf("err: %w", err)
	}
	defer source.Close()

	clientID := spiffeid.RequireFromString(clientIDStr)
	tlsConfig := tlsconfig.MTLSServerConfig(source, source, tlsconfig.AuthorizeID(clientID))

	grpcServer := grpc.NewServer(grpc.Creds(credentials.NewTLS(tlsConfig)))
	pb.RegisterMessengerServer(grpcServer, &server{})

	lis, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return fmt.Errorf("listen err: %w", err)
	}
	log.Printf("listening]: %s", listenAddr)
	return grpcServer.Serve(lis)
}