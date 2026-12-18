package aquariumv1

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

// This is a compile-time assertion to ensure that this generated file
// is compatible with the grpc package it is being compiled against.
// Requires gRPC-Go v1.64.0 or later.
const _ = grpc.SupportPackageIsVersion9

const (
	AquariumService_GetTank_FullMethodName   = "/aquarium.v1.AquariumService/GetTank"
	AquariumService_ListTanks_FullMethodName = "/aquarium.v1.AquariumService/ListTanks"
	AquariumService_GetShard_FullMethodName  = "/aquarium.v1.AquariumService/GetShard"
)

// AquariumServiceClient is the client API for AquariumService service.
//
// For semantics around ctx use and closing/ending streaming RPCs, please refer to https://pkg.go.dev/google.golang.org/grpc/?tab=doc#ClientConn.NewStream.
//
// AquariumService — синхронный контракт между микросервисами.
// schedule-service вызывает GetTank / ListTanks по gRPC.
type AquariumServiceClient interface {
	GetTank(ctx context.Context, in *GetTankRequest, opts ...grpc.CallOption) (*GetTankResponse, error)
	ListTanks(ctx context.Context, in *ListTanksRequest, opts ...grpc.CallOption) (*ListTanksResponse, error)
	GetShard(ctx context.Context, in *GetShardRequest, opts ...grpc.CallOption) (*GetShardResponse, error)
}

type aquariumServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewAquariumServiceClient(cc grpc.ClientConnInterface) AquariumServiceClient {
	return &aquariumServiceClient{cc}
}

func (c *aquariumServiceClient) GetTank(ctx context.Context, in *GetTankRequest, opts ...grpc.CallOption) (*GetTankResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetTankResponse)
	err := c.cc.Invoke(ctx, AquariumService_GetTank_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *aquariumServiceClient) ListTanks(ctx context.Context, in *ListTanksRequest, opts ...grpc.CallOption) (*ListTanksResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ListTanksResponse)
	err := c.cc.Invoke(ctx, AquariumService_ListTanks_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *aquariumServiceClient) GetShard(ctx context.Context, in *GetShardRequest, opts ...grpc.CallOption) (*GetShardResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetShardResponse)
	err := c.cc.Invoke(ctx, AquariumService_GetShard_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// AquariumServiceServer is the server API for AquariumService service.
// All implementations must embed UnimplementedAquariumServiceServer
// for forward compatibility.
//
// AquariumService — синхронный контракт между микросервисами.
// schedule-service вызывает GetTank / ListTanks по gRPC.
type AquariumServiceServer interface {
	GetTank(context.Context, *GetTankRequest) (*GetTankResponse, error)
	ListTanks(context.Context, *ListTanksRequest) (*ListTanksResponse, error)
	GetShard(context.Context, *GetShardRequest) (*GetShardResponse, error)
	mustEmbedUnimplementedAquariumServiceServer()
}

// UnimplementedAquariumServiceServer must be embedded to have
// forward compatible implementations.
//
// NOTE: this should be embedded by value instead of pointer to avoid a nil
// pointer dereference when methods are called.
type UnimplementedAquariumServiceServer struct{}

func (UnimplementedAquariumServiceServer) GetTank(context.Context, *GetTankRequest) (*GetTankResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetTank not implemented")
}
func (UnimplementedAquariumServiceServer) ListTanks(context.Context, *ListTanksRequest) (*ListTanksResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ListTanks not implemented")
}
func (UnimplementedAquariumServiceServer) GetShard(context.Context, *GetShardRequest) (*GetShardResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetShard not implemented")
}
func (UnimplementedAquariumServiceServer) mustEmbedUnimplementedAquariumServiceServer() {}
func (UnimplementedAquariumServiceServer) testEmbeddedByValue()                         {}

// UnsafeAquariumServiceServer may be embedded to opt out of forward compatibility for this service.
// Use of this interface is not recommended, as added methods to AquariumServiceServer will
// result in compilation errors.
type UnsafeAquariumServiceServer interface {
	mustEmbedUnimplementedAquariumServiceServer()
}

func RegisterAquariumServiceServer(s grpc.ServiceRegistrar, srv AquariumServiceServer) {
	// If the following call pancis, it indicates UnimplementedAquariumServiceServer was
	// embedded by pointer and is nil.  This will cause panics if an
	// unimplemented method is ever invoked, so we test this at initialization
	// time to prevent it from happening at runtime later due to I/O.
	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&AquariumService_ServiceDesc, srv)
}

func _AquariumService_GetTank_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetTankRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AquariumServiceServer).GetTank(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AquariumService_GetTank_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AquariumServiceServer).GetTank(ctx, req.(*GetTankRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AquariumService_ListTanks_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ListTanksRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AquariumServiceServer).ListTanks(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AquariumService_ListTanks_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AquariumServiceServer).ListTanks(ctx, req.(*ListTanksRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AquariumService_GetShard_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetShardRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AquariumServiceServer).GetShard(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: AquariumService_GetShard_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AquariumServiceServer).GetShard(ctx, req.(*GetShardRequest))
	}
	return interceptor(ctx, in, info, handler)
}

// AquariumService_ServiceDesc is the grpc.ServiceDesc for AquariumService service.
// It's only intended for direct use with grpc.RegisterService,
// and not to be introspected or modified (even as a copy)
var AquariumService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "aquarium.v1.AquariumService",
	HandlerType: (*AquariumServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "GetTank",
			Handler:    _AquariumService_GetTank_Handler,
		},
		{
			MethodName: "ListTanks",
			Handler:    _AquariumService_ListTanks_Handler,
		},
		{
			MethodName: "GetShard",
			Handler:    _AquariumService_GetShard_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "aquarium/v1/aquarium.proto",
}
