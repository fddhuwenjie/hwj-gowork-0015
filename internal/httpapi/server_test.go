package httpapi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"radioscheduler/internal/service"
	"radioscheduler/internal/storage"
)

type fakeClock struct {
	t time.Time
}

func (f *fakeClock) Now() time.Time {
	return f.t
}

func newTestServer() *httptest.Server {
	store := storage.NewMemoryStore()
	clk := &fakeClock{t: time.Now()}
	svc := service.NewScheduler(store, clk)
	handler := NewServer(svc)
	return httptest.NewServer(handler)
}

func TestRegisterStationAPI(t *testing.T) {
	server := newTestServer()
	defer server.Close()

	body := bytes.NewBufferString(`{"name":"测试电台"}`)
	resp, err := http.Post(server.URL+"/stations", "application/json", body)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("期望 201，实际 %d", resp.StatusCode)
	}
}

func TestCreateShiftAPI(t *testing.T) {
	server := newTestServer()
	defer server.Close()

	// 先注册电台和呼号
	resp, _ := http.Post(server.URL+"/stations", "application/json", bytes.NewBufferString(`{"name":"电台1"}`))
	resp.Body.Close()
	resp, _ = http.Post(server.URL+"/callsigns", "application/json", bytes.NewBufferString(`{"name":"呼号1"}`))
	resp.Body.Close()

	// 需要获取 ID，这里直接模拟已知 ID，但实际应用中应该查询列表获取，简化处理
	// 这里仅测试创建班次接口连通性，详细逻辑已在 service 层测试。
	// 为了完整，我们构造一个带占位ID的请求，期望 404，因为ID不存在。
	payload := `{"station_id":"nonexistent","callsign_id":"nonexistent","start":"2024-01-01T10:00:00Z","end":"2024-01-01T12:00:00Z"}`
	resp, err := http.Post(server.URL+"/shifts", "application/json", bytes.NewBufferString(payload))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("期望 404，实际 %d", resp.StatusCode)
	}
}

func TestCheckInAPI(t *testing.T) {
	server := newTestServer()
	defer server.Close()
	payload := bytes.NewBufferString(`{"time":"2024-01-01T10:00:00Z"}`)
	resp, err := http.Post(server.URL+"/shifts/999/checkin", "application/json", payload)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("不存在班次签到应返回 404，实际 %d", resp.StatusCode)
	}
}
