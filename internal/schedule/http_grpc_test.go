package schedule

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aquariumcare/planner/internal/domain"
	aquariumv1 "github.com/aquariumcare/planner/internal/pb/aquariumv1"
	schedulev1 "github.com/aquariumcare/planner/internal/pb/schedulev1"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

func TestHTTPScheduleRoutes(t *testing.T) {
	svc, _, _, tankID := setup(t)
	h := NewHTTP(svc).Routes()

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	require.Equal(t, 200, w.Code)

	body := `{"kind":"feeding","interval_hours":24}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tanks/"+tankID+"/schedules", bytes.NewBufferString(body))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, 201, w.Code)

	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/tanks/"+tankID+"/schedules", nil))
	require.Equal(t, 200, w.Code)

	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/tanks/"+tankID+"/tasks", nil))
	require.Equal(t, 200, w.Code)
	var tasks []domain.CareTask
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &tasks))
	require.NotEmpty(t, tasks)

	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/reminders?tank_id="+tankID, nil))
	require.Equal(t, 200, w.Code)

	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/scanner/run", nil))
	require.Equal(t, 200, w.Code)

	complete := `{"tank_id":"` + tankID + `","notes":"ok"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/tasks/"+tasks[0].ID+"/complete", bytes.NewBufferString(complete))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, 200, w.Code)

	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/tanks/"+tankID+"/history", nil))
	require.Equal(t, 200, w.Code)

	req = httptest.NewRequest(http.MethodPost, "/api/v1/tanks/"+tankID+"/schedules", bytes.NewBufferString(`{`))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, 400, w.Code)
	require.Contains(t, w.Body.String(), "некорректный JSON")

	req = httptest.NewRequest(http.MethodPost, "/api/v1/tanks/"+tankID+"/schedules", bytes.NewBufferString(`{"kind":"nope","interval_hours":24}`))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, 400, w.Code)
	require.Contains(t, w.Body.String(), "недопустимый вид ухода")

	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/tasks/missing/complete", bytes.NewBufferString(`{"tank_id":"`+tankID+`"}`)))
	require.Equal(t, 404, w.Code)
	require.Contains(t, w.Body.String(), "задача не найдена")
}

func TestGRPCScheduleServer(t *testing.T) {
	svc, _, _, tankID := setup(t)
	ctx := context.Background()
	_, err := svc.CreateSchedule(ctx, domain.CareSchedule{TankID: tankID, Kind: domain.KindWaterChange, IntervalHours: 48, NextDueAt: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)})
	require.NoError(t, err)
	gs := NewGRPC(svc)
	due, err := gs.ListDueTasks(ctx, &schedulev1.ListDueTasksRequest{TankId: tankID})
	require.NoError(t, err)
	require.NotEmpty(t, due.Tasks)
	_, err = gs.CompleteTask(ctx, &schedulev1.CompleteTaskRequest{TankId: tankID, TaskId: due.Tasks[0].Id, Notes: "done"})
	require.NoError(t, err)
	_, err = gs.CompleteTask(ctx, &schedulev1.CompleteTaskRequest{TaskId: ""})
	require.Error(t, err)
}

type fakeAqua struct {
	tank *aquariumv1.Tank
	err  error
}

func (f fakeAqua) GetTank(ctx context.Context, in *aquariumv1.GetTankRequest, opts ...grpc.CallOption) (*aquariumv1.GetTankResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &aquariumv1.GetTankResponse{Tank: f.tank}, nil
}
func (f fakeAqua) ListTanks(context.Context, *aquariumv1.ListTanksRequest, ...grpc.CallOption) (*aquariumv1.ListTanksResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &aquariumv1.ListTanksResponse{}, nil
}
func (f fakeAqua) GetShard(context.Context, *aquariumv1.GetShardRequest, ...grpc.CallOption) (*aquariumv1.GetShardResponse, error) {
	return &aquariumv1.GetShardResponse{}, nil
}

func TestGRPCTankClient(t *testing.T) {
	c := NewGRPCTankClientFrom(fakeAqua{tank: &aquariumv1.Tank{
		Id: "t", OwnerId: "o", Name: "n", VolumeLiters: 10, TankType: "freshwater", ShardIndex: 1,
		Inhabitants: []*aquariumv1.Inhabitant{{Id: "i", Species: "s", Count: 2, Notes: "n"}},
	}})
	tank, err := c.GetTank(context.Background(), "t")
	require.NoError(t, err)
	require.Equal(t, "t", tank.ID)
	require.Len(t, tank.Inhabitants, 1)
	list, err := c.ListTanks(context.Background(), "o")
	require.NoError(t, err)
	require.Empty(t, list)
	c = NewGRPCTankClientFrom(fakeAqua{err: errors.New("x")})
	_, err = c.GetTank(context.Background(), "t")
	require.Error(t, err)
	_, err = c.ListTanks(context.Background(), "o")
	require.Error(t, err)
}
