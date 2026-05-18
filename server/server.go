package server

import (
	"context"
	"crypto/tls"
	"log"
	"net/http"
	"os"

	"connectrpc.com/grpcreflect"
	"github.com/vdntruong/grpcgorust/gen/calculator/v1/calculatorv1connect"
)

type Server struct {
	Server *http.Server
}

func NewServer(ctx context.Context) *Server {
	var addr = ":8080"
	var tlsConfig *tls.Config

	// For gRPC clients, it's convenient to support HTTP/2 without TLS.
	p := new(http.Protocols)
	p.SetHTTP1(true)
	p.SetHTTP2(true)
	p.SetUnencryptedHTTP2(true)

	// if ENABLE_TLS is true, use TLS, otherwise use HTTP/2 Cleartext
	if os.Getenv("ENABLE_TLS") == "true" {
		cert, err := tls.LoadX509KeyPair("./ssl/server.crt", "./ssl/server.pem")
		if err != nil {
			log.Fatal("Error loading key pair: ", err)
		}

		tlsConfig = &tls.Config{
			Certificates: []tls.Certificate{cert},
			// Populate NextProtos for ALPN so HTTP/2 (h2) is negotiated over TLS correctly
			NextProtos: []string{"h2", "http/1.1"},
		}

		addr = ":8083"
		p.SetUnencryptedHTTP2(false)
	}

	mux := http.NewServeMux()
	path, handler := calculatorv1connect.NewCalculatorServiceHandler(&calculatorServiceServer{})
	mux.Handle(path, handler)

	reflector := grpcreflect.NewStaticReflector(
		calculatorv1connect.CalculatorServiceName,
	)
	mux.Handle(grpcreflect.NewHandlerV1(reflector))
	mux.Handle(grpcreflect.NewHandlerV1Alpha(reflector))

	srv := &http.Server{
		Addr:      addr,
		Handler:   mux,
		Protocols: p,
		TLSConfig: tlsConfig,
	}

	return &Server{Server: srv}
}
