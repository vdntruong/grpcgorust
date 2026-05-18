## JSON vs Protocol Buffers

## HTTP/1.1 vs HTTP/2

How HTTP 1 workds:
- TCP connection per request
- Plaintext headers
- Request / Response

How HTTP 2 workds:
- One TCP connection
- Server push (we don't have to wait for the client to ask for something)
- Streams (multiplexing, we can send multiple requests and responses in parallel on the same connection)
- Binary 
- Optional: Compression, encryption - SSL/TLS is default, flow control

## REST vs gRPC

gRPC is API oriented, REST is resource oriented

REST:
- Text based / JSON / XML
- HTTP/1.1 (rarely HTTP/2) as the underlying transport protocol
- Supports request / response (Unary)

gRPC:
- RPC framework that uses HTTP/2 as the underlying transport protocol
- Uses Protocol Buffers as the interface definition language
- Supports 4 types of streaming (Unary, Server-streaming, Client-streaming, Bi-directional streaming)
- Supports authentication, encryption, and compression

## gRPC

### Features

#### Scalable: Can scale to handle millions of requests per second

Server: Async
Client: Async or Blocking

#### Performance: Can handle millions of requests per second

#### Security: Supports authentication, encryption, and compression

Schema based serialization
Easy SSL certificates initialization
Interceptors for Auth

### 4 types of gRPC APIs:

#### 1. Unary

- Client sends a single request
- Server sends a single response

#### 2. Server-streaming

- Client sends a single request
- Server sends a stream of responses

#### 3. Client-streaming

- Client sends a stream of requests
- Server sends a single response

#### 4. Bi-directional streaming

- Client sends a stream of requests
- Server sends a stream of responses

## References

- What is gRPC: https://grpc.io/docs/what-is-grpc/introduction/
- Concepts: https://grpc.io/docs/what-is-grpc/core-concepts/
- Features: https://grpc.io/docs/guides/
