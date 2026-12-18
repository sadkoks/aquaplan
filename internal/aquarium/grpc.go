package aquarium

import (
	"context"
	"strings" 

	"github.com/aquariumcare/planner/internal/domain"
	aquariumv1 "github.com/aquariumcare/planner/internal/pb/aquariumv1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GRPCServer struct {
	aquariumv1.UnimplementedAquariumServiceServer
	svc *Service
}

func NewGRPC(svc *Service) *GRPCServer {
	return &GRPCServer{svc: svc}
}

func (s *GRPCServer) GetTank(ctx context.Context, req *aquariumv1.GetTankRequest) (*aquariumv1.GetTankResponse, error) {
	t, err := s.svc.GetTank(ctx, req.GetId())
	if err != nil {
		return nil, mapErr(err)
	}
	return &aquariumv1.GetTankResponse{Tank: toProto(t)}, nil
}

func (s *GRPCServer) ListTanks(ctx context.Context, req *aquariumv1.ListTanksRequest) (*aquariumv1.ListTanksResponse, error) {
	tanks, err := s.svc.ListTanks(ctx, req.GetOwnerId())
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]*aquariumv1.Tank, 0, len(tanks))
	for _, t := range tanks {
		out = append(out, toProto(t))
	}
	return &aquariumv1.ListTanksResponse{Tanks: out}, nil
}

func (s *GRPCServer) GetShard(ctx context.Context, req *aquariumv1.GetShardRequest) (*aquariumv1.GetShardResponse, error) {
	info, err := s.svc.ShardOf(req.GetAquariumId())
	if err != nil {
		return nil, mapErr(err)
	}
	return &aquariumv1.GetShardResponse{
		AquariumId: info.AquariumID,
		ShardIndex: int32(info.ShardIndex),
		ShardCount: int32(info.ShardCount),
		Algorithm:  info.Algorithm,
	}, nil
}

func toProto(t domain.Tank) *aquariumv1.Tank {
	ins := make([]*aquariumv1.Inhabitant, 0, len(t.Inhabitants))
	for _, in := range t.Inhabitants {
		ins = append(ins, &aquariumv1.Inhabitant{
			Id:      in.ID,
			Species: in.Species,
			Count:   int32(in.Count),
			Notes:   in.Notes,
		})
	}
	return &aquariumv1.Tank{
		Id:           t.ID,
		OwnerId:      t.OwnerID,
		Name:         t.Name,
		VolumeLiters: t.VolumeLiters,
		TankType:     t.TankType,
		ShardIndex:   int32(t.ShardIndex),
		Inhabitants:  ins,
	}
}

func mapErr(err error) error {
	code := codes.Internal
	switch httpserverStatus(err) {
	case 400:
		code = codes.InvalidArgument
	case 404:
		code = codes.NotFound
	case 409:
		code = codes.AlreadyExists
	}
	return status.Error(code, err.Error())
}

func httpserverStatus(err error) int {
	if err == nil {
		return 200
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "not found"):
		return 404
	case strings.Contains(msg, "already exists"):
		return 409
	case strings.Contains(msg, "required"), strings.Contains(msg, "invalid"), strings.Contains(msg, "must "):
		return 400
	default:
		return 500
	}
}
