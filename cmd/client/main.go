package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"connectrpc.com/connect"
	calculatorv1 "github.com/vdntruong/grpcgorust/gen/calculator/v1"
	"github.com/vdntruong/grpcgorust/gen/calculator/v1/calculatorv1connect"
	"golang.org/x/net/http2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func main() {
	serverAddr := "http://localhost:8080"
	httpClient := newHTTPClient()

	if os.Getenv("ENABLE_TLS") == "true" {
		serverAddr = "https://localhost:8083"
		httpClient = newHTTPClientWithTLS()
	}

	client := calculatorv1connect.NewCalculatorServiceClient(httpClient, serverAddr, connect.WithGRPC())

	// sum(client)
	// average(client)
	// decrease(client)
	echo(client)
}

func sum(client calculatorv1connect.CalculatorServiceClient) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := client.Sum(
		ctx,
		connect.NewRequest(&calculatorv1.SumRequest{
			A: 1,
			B: 2,
		}),
	)
	if err != nil {
		fmt.Println(err)

		if e, ok := status.FromError(err); ok {
			fmt.Println(e.Code())
			fmt.Println(e.Message())
			fmt.Println(e.Details())

			if e.Code() == codes.InvalidArgument {
				fmt.Println("Invalid argument: sent a negative number")
			}

			return
		}

		fmt.Println(connect.CodeOf(err))
		if connectErr := new(connect.Error); errors.As(err, &connectErr) {
			fmt.Println(connectErr.Message())
			fmt.Println(connectErr.Details())
		}
	}

	fmt.Println(resp.Msg.GetResult())
}

func average(client calculatorv1connect.CalculatorServiceClient) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	stream := client.Average(ctx)

	for _, number := range []int64{1, 2, 3, 4, 5} {
		err := stream.Send(&calculatorv1.AverageRequest{
			Number: number,
		})
		if err != nil {
			fmt.Println("failed to send a number:", err)
			return
		}
		fmt.Println("sent a number:", number)
	}

	resp, err := stream.CloseAndReceive()
	if err != nil {

		if e, ok := status.FromError(err); ok {
			fmt.Println(e.Code())
			fmt.Println(e.Message())
			fmt.Println(e.Details())
			return
		}

		fmt.Println(connect.CodeOf(err))
		if connectErr := new(connect.Error); errors.As(err, &connectErr) {
			fmt.Println(connectErr.Message())
			fmt.Println(connectErr.Details())
		}

		fmt.Println(err)
		return
	}

	fmt.Println("Average: ", resp.Msg.GetResult())
}

func decrease(client calculatorv1connect.CalculatorServiceClient) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	number := int64(10)
	decreaseBy := int64(3)

	fmt.Printf("Sending decrease for %d, %d\n", number, decreaseBy)

	stream, err := client.Decrease(
		ctx,
		connect.NewRequest(&calculatorv1.DecreaseRequest{
			Number:     number,
			DecreaseBy: decreaseBy,
		}),
	)
	if err != nil {

		if e, ok := status.FromError(err); ok {
			fmt.Println(e.Code())
			fmt.Println(e.Message())
			fmt.Println(e.Details())
			return
		}

		fmt.Println(connect.CodeOf(err))
		if connectErr := new(connect.Error); errors.As(err, &connectErr) {
			fmt.Println(connectErr.Message())
			fmt.Println(connectErr.Details())
		}
		return
	}

	for stream.Receive() {
		if err := stream.Err(); err != nil {
			fmt.Println("failed to receive: ", err)
			return
		}

		fmt.Println("Number: ", stream.Msg().GetResult())
	}
	fmt.Println("Stream closed")
}

func echo(client calculatorv1connect.CalculatorServiceClient) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	stream := client.Echo(ctx)
	defer stream.CloseRequest() // optional but good practice

	for _, message := range []string{"hello", "how", "are", "you?"} {
		if err := stream.Send(&calculatorv1.EchoRequest{Message: message}); err != nil {
			log.Fatalln("failed to send a message:", err)
		}

		log.Println("sent a message:", message)

		resp, err := stream.Receive()
		if err != nil {
			log.Fatalln("failed to receive a message:", err)
		}
		log.Println("received a message:", resp.GetMessage())
	}

}

func newHTTPClient() *http.Client {
	return &http.Client{
		Transport: &http2.Transport{
			AllowHTTP: true,
			// trick used to force H2C (HTTP/2 Cleartext) when TLS is disabled
			DialTLSContext: func(ctx context.Context, network, addr string, _ *tls.Config) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, network, addr)
			},
		},
	}
}

func newHTTPClientWithTLS() *http.Client {
	caCert, err := os.ReadFile("./ssl/ca.crt")
	if err != nil {
		log.Fatal("failed to read ca cert: ", err)
	}

	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM(caCert)

	tlsConfig := &tls.Config{
		RootCAs: caCertPool,
	}

	return &http.Client{
		Transport: &http2.Transport{
			TLSClientConfig: tlsConfig,
		},
	}
}
