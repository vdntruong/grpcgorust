package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"time"

	"connectrpc.com/connect"
	calculatorv1 "github.com/vdntruong/grpcgorust/gen/calculator/v1"
	calculatorv1connect "github.com/vdntruong/grpcgorust/gen/calculator/v1/calculatorv1connect"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type calculatorServiceServer struct {
	calculatorv1connect.UnimplementedCalculatorServiceHandler
}

func (s *calculatorServiceServer) Sum(
	ctx context.Context,
	req *connect.Request[calculatorv1.SumRequest],
) (*connect.Response[calculatorv1.SumResponse], error) {
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return nil, errors.New("can't access headers: no CallInfo for handler context")
	}

	log.Printf("A: %d, B: %d", req.Msg.GetA(), req.Msg.GetB())

	if req.Msg.GetA() <= 0 {
		return nil, status.Errorf(
			codes.InvalidArgument,
			"A must be greater than 0",
		)
	}
	if req.Msg.GetB() <= 0 {
		return nil, status.Errorf(
			codes.InvalidArgument,
			"B must be greater than 0",
		)
	}

	callInfo.ResponseHeader().Set("Calculator-Version", "v1")
	res, err := sum(ctx, req.Msg.GetA(), req.Msg.GetB())
	if err != nil {
		return nil, connect.NewError(connect.CodeUnknown, err)
	}

	return connect.NewResponse(&calculatorv1.SumResponse{
		Result: res,
	}), nil
}

func (s *calculatorServiceServer) Average(
	ctx context.Context,
	stream *connect.ClientStream[calculatorv1.AverageRequest],
) (*connect.Response[calculatorv1.AverageResponse], error) {
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return nil, errors.New("can't access headers: no CallInfo for handler context")
	}

	var numbers []int64
	for stream.Receive() {
		log.Println("Number: ", stream.Msg().GetNumber())
		numbers = append(numbers, stream.Msg().GetNumber())
	}
	if err := stream.Err(); err != nil {
		return nil, connect.NewError(connect.CodeUnknown, err)
	}

	callInfo.ResponseHeader().Set("Calculator-Version", "v1")
	res, err := average(ctx, numbers)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnknown, err)
	}

	return connect.NewResponse(&calculatorv1.AverageResponse{
		Result: res,
	}), nil
}

func (s *calculatorServiceServer) Decrease(
	ctx context.Context,
	req *connect.Request[calculatorv1.DecreaseRequest],
	stream *connect.ServerStream[calculatorv1.DecreaseResponse],
) error {
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return errors.New("can't access headers: no CallInfo for handler context")
	}

	log.Printf("Number: %d, Decrease By: %d", req.Msg.GetNumber(), req.Msg.GetDecreaseBy())

	if req.Msg.GetNumber() <= 0 {
		return status.Errorf(
			codes.InvalidArgument,
			"Number must be greater than 0",
		)
	}
	if req.Msg.GetDecreaseBy() <= 0 {
		return status.Errorf(
			codes.InvalidArgument,
			"DecreaseBy must be greater than 0",
		)
	}

	callInfo.ResponseHeader().Set("Calculator-Version", "v1")
	number := req.Msg.GetNumber()
	for {
		time.Sleep(500 * time.Millisecond)

		res, err := decrease(ctx, number, req.Msg.GetDecreaseBy())
		if err != nil {
			// WHY WE SEND ERROR BUT CLIENT NOT RECEIVE ERROR?
			fmt.Println("Stream closed")
			return connect.NewError(connect.CodeUnknown, err)
		}
		if res <= 0 {
			fmt.Println("Number <= 0, Stream closed")
			break
		}

		fmt.Printf("Sending: %d\n", res)
		if err := stream.Send(&calculatorv1.DecreaseResponse{
			Result: res,
		}); err != nil {
			return connect.NewError(connect.CodeUnknown, err)
		}

		number = res
	}

	return nil
}

func (s *calculatorServiceServer) Echo(
	ctx context.Context,
	stream *connect.BidiStream[calculatorv1.EchoRequest, calculatorv1.EchoResponse],
) error {
	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
	if !ok {
		return errors.New("can't access headers: no CallInfo for handler context")
	}

	for {
		time.Sleep(500 * time.Millisecond)

		req, err := stream.Receive()
		if errors.Is(err, io.EOF) {
			fmt.Println("Stream closed")
			return nil
		}
		if err != nil {
			return connect.NewError(connect.CodeUnknown, err)
		}

		log.Println("Message: ", req.GetMessage())

		callInfo.ResponseHeader().Set("Calculator-Version", "v1")
		if err := stream.Send(&calculatorv1.EchoResponse{
			Message: fmt.Sprintf("Echo: %s", req.GetMessage()),
		}); err != nil {
			return connect.NewError(connect.CodeUnknown, err)
		}
	}
}

// func (s *greetServiceServer) Greet(ctx context.Context, req *connect.Request[greetv1.GreetRequest]) (*connect.Response[greetv1.GreetResponse], error) {
// 	callInfo, ok := connect.CallInfoForHandlerContext(ctx)
// 	if !ok {
// 		return nil, errors.New("can't access headers: no CallInfo for handler context")
// 	}

// 	log.Println("Request: ", req.Msg.GetMessage())

// 	msg, err := greet(ctx, 0, req.Msg.GetMessage())
// 	if err != nil {
// 		return nil, connect.NewError(connect.CodeUnknown, err)
// 	}

// 	callInfo.ResponseHeader().Set("Greet-Version", "v1")
// 	return connect.NewResponse(&greetv1.GreetResponse{
// 		Message: msg,
// 	}), nil
// }
