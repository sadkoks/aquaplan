package aquarium

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aquariumcare/planner/internal/domain"
	aquariumv1 "github.com/aquariumcare/planner/internal/pb/aquariumv1"
	"github.com/aquariumcare/planner/internal/pkg/httpserver"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestHTTPRoutes(t *testing.T) {
	svc, _, _, _ := setupSvc(t)
	h := NewHTTP(svc).Routes()

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, 200, w.Code)

	body := `{"name":"Nano","volume_liters":40,"tank_type":"freshwater"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/tanks", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, 201, w.Code)
	var tank domain.Tank
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &tank))

	req = httptest.NewRequest(http.MethodGet, "/api/v1/tanks", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, 200, w.Code)

	req = httptest.NewRequest(http.MethodGet, "/api/v1/tanks/"+tank.ID, nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, 200, w.Code)

	req = httptest.NewRequest(http.MethodGet, "/api/v1/tanks/"+tank.ID+"/shard", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, 200, w.Code)

	inBody := `{"species":"Guppy","count":5}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/tanks/"+tank.ID+"/inhabitants", bytes.NewBufferString(inBody))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, 201, w.Code)
	var in domain.Inhabitant
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &in))

	req = httptest.NewRequest(http.MethodGet, "/api/v1/tanks/"+tank.ID+"/inhabitants", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, 200, w.Code)

	pBody := `{"ph":7.1,"temperature_c":25}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/tanks/"+tank.ID+"/parameters", bytes.NewBufferString(pBody))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, 201, w.Code)

	req = httptest.NewRequest(http.MethodGet, "/api/v1/tanks/"+tank.ID+"/parameters", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, 200, w.Code)

	req = httptest.NewRequest(http.MethodPut, "/api/v1/tanks/"+tank.ID, bytes.NewBufferString(`{"name":"Nano+","volume_liters":45,"tank_type":"freshwater"}`))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, 200, w.Code)

	req = httptest.NewRequest(http.MethodDelete, "/api/v1/tanks/"+tank.ID+"/inhabitants/"+in.ID, nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, 204, w.Code)

	req = httptest.NewRequest(http.MethodDelete, "/api/v1/tanks/"+tank.ID, nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, 204, w.Code)

	req = httptest.NewRequest(http.MethodGet, "/api/v1/tanks/missing", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, 404, w.Code)
	require.Contains(t, w.Body.String(), "аквариум не найден")

	req = httptest.NewRequest(http.MethodPost, "/api/v1/tanks", bytes.NewBufferString(`{`))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, 400, w.Code)
	require.Contains(t, w.Body.String(), "некорректный JSON")

	req = httptest.NewRequest(http.MethodPost, "/api/v1/tanks", bytes.NewBufferString(`{"name":"","volume_liters":10,"tank_type":"freshwater"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	require.Equal(t, 400, w.Code)
	require.Contains(t, w.Body.String(), "укажите название")
}

func TestGRPCServer(t *testing.T) {
	svc, _, _, _ := setupSvc(t)
	ctx := context.Background()
	tank, err := svc.CreateTank(ctx, domain.Tank{OwnerID: "demo", Name: "G", VolumeLiters: 80, TankType: domain.TankFreshwater, CreatedAt: time.Now()})
	require.NoError(t, err)
	gs := NewGRPC(svc)

	resp, err := gs.GetTank(ctx, &aquariumv1.GetTankRequest{Id: tank.ID})
	require.NoError(t, err)
	require.Equal(t, tank.ID, resp.Tank.Id)

	list, err := gs.ListTanks(ctx, &aquariumv1.ListTanksRequest{OwnerId: "demo"})
	require.NoError(t, err)
	require.NotEmpty(t, list.Tanks)

	sh, err := gs.GetShard(ctx, &aquariumv1.GetShardRequest{AquariumId: tank.ID})
	require.NoError(t, err)
	require.Equal(t, int32(tank.ShardIndex), sh.ShardIndex)

	_, err = gs.GetTank(ctx, &aquariumv1.GetTankRequest{Id: "nope"})
	require.Error(t, err)
	st, ok := status.FromError(err)
	require.True(t, ok)
	require.Equal(t, codes.NotFound, st.Code())

	_, err = gs.ListTanks(ctx, &aquariumv1.ListTanksRequest{OwnerId: ""})
	require.Error(t, err)
	_, err = gs.GetShard(ctx, &aquariumv1.GetShardRequest{AquariumId: ""})
	require.Error(t, err)
}

func TestMapErrCodes(t *testing.T) {
	require.Equal(t, codes.InvalidArgument, status.Code(mapErr(errStr("name is required"))))
	require.Equal(t, codes.InvalidArgument, status.Code(mapErr(errStr("укажите название"))))
	require.Equal(t, codes.AlreadyExists, status.Code(mapErr(errStr("already exists"))))
	require.Equal(t, codes.AlreadyExists, status.Code(mapErr(errStr("аквариум уже существует"))))
	require.Equal(t, codes.NotFound, status.Code(mapErr(errStr("аквариум не найден"))))
	require.Equal(t, codes.Internal, status.Code(mapErr(errStr("boom"))))
	require.Equal(t, 200, httpserver.StatusFrom(nil))
}

type errStr string

func (e errStr) Error() string { return string(e) }
