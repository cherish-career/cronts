package interfaces

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cherish-career/cronts/cronts/internal/biz"
	"github.com/cherish-career/cronts/cronts/internal/service"
	"github.com/gin-gonic/gin"
)

type consoleRepo struct {
	biz.TimerRepo
	query biz.DashboardQuery
}

func (r *consoleRepo) Dashboard(_ context.Context, q biz.DashboardQuery) (*biz.Dashboard, error) {
	r.query = q
	return &biz.Dashboard{Timers: []biz.TimerRow{
		{Status: 2, Cron: "0 * * * * * *"},
		{Status: 1, Cron: "0 * * * * * *"},
		{Status: 2, Cron: "0 0 0 1 1 * 2020"},
	}}, nil
}

func TestDashboard(t *testing.T) {
	repo := &consoleRepo{}
	uc := biz.NewCrontsUseCase(nil, repo, nil, nil, nil, nil)
	h := NewHandler(service.NewCrontsService(uc, nil, nil))
	router := gin.New()
	router.GET("/dashboard", h.Dashboard)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/dashboard?search=demo", nil))
	if w.Code != 200 || repo.query.View != "timers" || repo.query.Page != 1 || repo.query.Search != "demo" {
		t.Fatalf("invalid default query: %+v, HTTP %d", repo.query, w.Code)
	}
	var got struct {
		Data biz.Dashboard `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	rows := got.Data.Timers
	if len(rows) != 3 || rows[0].Next == nil || rows[1].Next != nil || rows[2].Next != nil {
		t.Errorf("unexpected next execution times: %+v", rows)
	}
}

func TestDashboardRejectsInvalidQueries(t *testing.T) {
	h := &Handler{}
	r := gin.New()
	r.GET("/dashboard", h.Dashboard)
	r.POST("/pauseTimer", h.PauseTimer)
	for _, query := range []string{"view=other", "page=-1", "page=0", "status=3", "view=runs&status=4", "timerId=-1", "page=abc"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/dashboard?"+query, nil))
		if w.Code != 400 {
			t.Errorf("%s returned %d", query, w.Code)
		}
	}
	for _, body := range []string{`{"timerId":1}`, `{"app":"x","timerId":0}`, `{}`} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("POST", "/pauseTimer", strings.NewReader(body)))
		if w.Code != 400 {
			t.Errorf("%s returned %d", body, w.Code)
		}
	}
}
