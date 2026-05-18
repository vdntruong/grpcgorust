package main

import (
	"context"
	"crypto/tls"
	"log"
	"net"

	"github.com/vdntruong/grpcgorust/server"
)

func main() {
	ctx := context.Background()
	srv := server.NewServer(ctx)

	ln, err := net.Listen("tcp", srv.Server.Addr)
	if err != nil {
		log.Fatal("Listener failed: ", err.Error())
	}
	defer ln.Close()

	var listener net.Listener = ln
	if srv.Server.TLSConfig != nil {
		listener = tls.NewListener(ln, srv.Server.TLSConfig)
	}
	defer listener.Close()

	log.Println("Server is running at ", srv.Server.Addr)
	if err := srv.Server.Serve(listener); err != nil {
		log.Fatal("Server failed: ", err.Error())
	}
}
