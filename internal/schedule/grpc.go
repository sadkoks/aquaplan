package schedule

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aquariumcare/planner/internal/domain"
	aquariumv1 "github.com/aquariumcare/planner/internal/pb/aquariumv1"
	schedulev1 "github.com/aquariumcare/planner/internal/pb/schedulev1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type GRPCServer struct {
	schedulev1.UnimplementedScheduleServiceServer
	svc *Service
}

func NewGRPC(svc *Service) *GRPCServer {
	return &GRPCServer{svc: svc}
}

func (s *GRPCServer) ListDueTasks(ctx context.Context, req *schedulev1.ListDueTasksRequest) (*schedulev1.ListDueTasksResponse, error) {
	tasks, err := s.svc.Reminders(ctx, req.GetTankId())
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]*schedulev1.CareTask, 0, len(tasks))
	for _, t := range tasks {
		out = append(out, toProtoTask(t))
	}
	return &schedulev1.ListDueTasksResponse{Tasks: out}, nil
}

func (s *GRPCServer) CompleteTask(ctx context.Context, req *schedulev1.CompleteTaskRequest) (*schedulev1.CompleteTaskResponse, error) {
	t, err := s.svc.CompleteTask(ctx, req.GetTankId(), req.GetTaskId(), req.GetNotes())
	if err != nil {
		return nil, mapErr(err)
	}
	return &schedulev1.CompleteTaskResponse{Task: toProtoTask(t)}, nil
}

func toProtoTask(t domain.CareTask) *schedulev1.CareTask {
	return &schedulev1.CareTask{
		Id:         t.ID,
		TankId:     t.TankID,
		ScheduleId: t.ScheduleID,
		Kind:       t.Kind,
		Status:     t.Status,
		DueAt:      t.DueAt.UTC().Format(time.RFC3339),
		ShardIndex: int32(t.ShardIndex),
	}
}

func mapErr(err error) error {
	msg := err.Error()
	code := codes.Internal
	switch {
	case strings.Contains(msg, "not found"):
		code = codes.NotFound
	case strings.Contains(msg, "already"):
		code = codes.FailedPrecondition
	case strings.Contains(msg, "required"), strings.Contains(msg, "invalid"), strings.Contains(msg, "must "):
		code = codes.InvalidArgument
	}
	return status.Error(code, msg)
}

type GRPCTankClient struct {
	client aquariumv1.AquariumServiceClient
}

func NewGRPCTankClient(addr string) (*GRPCTankClient, *grpc.ClientConn, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	return &GRPCTankClient{client: aquariumv1.NewAquariumServiceClient(conn)}, conn, nil
}

func NewGRPCTankClientFrom(c aquariumv1.AquariumServiceClient) *GRPCTankClient {
	return &GRPCTankClient{client: c}
}

func tankFromProto(t *aquariumv1.Tank) domain.Tank {
	ins := make([]domain.Inhabitant, 0, len(t.GetInhabitants()))
	for _, in := range t.GetInhabitants() {
		ins = append(ins, domain.Inhabitant{
			ID:      in.GetId(),
			Species: in.GetSpecies(),
			Count:   int(in.GetCount()),
			Notes:   in.GetNotes(),
			TankID:  t.GetId(),
		})
	}
	return domain.Tank{
		ID:           t.GetId(),
		OwnerID:      t.GetOwnerId(),
		Name:         t.GetName(),
		VolumeLiters: t.GetVolumeLiters(),
		TankType:     t.GetTankType(),
		ShardIndex:   int(t.GetShardIndex()),
		Inhabitants:  ins,
	}
}

func (c *GRPCTankClient) GetTank(ctx context.Context, id string) (domain.Tank, error) {
	resp, err := c.client.GetTank(ctx, &aquariumv1.GetTankRequest{Id: id})
	if err != nil {
		return domain.Tank{}, err
	}
	return tankFromProto(resp.GetTank()), nil
}

func (c *GRPCTankClient) ListTanks(ctx context.Context, ownerID string) ([]domain.Tank, error) {
	resp, err := c.client.ListTanks(ctx, &aquariumv1.ListTanksRequest{OwnerId: ownerID})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Tank, 0, len(resp.GetTanks()))
	for _, t := range resp.GetTanks() {
		out = append(out, tankFromProto(t))
	}
	return out, nil
}

type MemoryTankClient struct {
	Tanks map[string]domain.Tank
	Err   error
}

func (m MemoryTankClient) GetTank(_ context.Context, id string) (domain.Tank, error) {
	if m.Err != nil {
		return domain.Tank{}, m.Err
	}
	t, ok := m.Tanks[id]
	if !ok {
		return domain.Tank{}, fmt.Errorf("tank not found")
	}
	return t, nil
}

func (m MemoryTankClient) ListTanks(_ context.Context, ownerID string) ([]domain.Tank, error) {
	if m.Err != nil {
		return nil, m.Err
	}
	var out []domain.Tank
	for _, t := range m.Tanks {
		if ownerID == "" || t.OwnerID == ownerID {
			out = append(out, t)
		}
	}
	return out, nil
}
