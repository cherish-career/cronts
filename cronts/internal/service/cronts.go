package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	pb "github.com/cherish-career/cronts/cronts/api/cronts/v1"
	"github.com/cherish-career/cronts/cronts/internal/biz"
	"github.com/cherish-career/cronts/cronts/internal/constant"
	"github.com/cherish-career/cronts/cronts/internal/utils"
)

func (s *CrontsService) CreateTimer(ctx context.Context, req *pb.CreateTimerRequest) (*pb.CreateTimerReply, error) {
	notify := req.GetNotifyHTTPParam()
	u, err := url.Parse(notify.GetUrl())
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") ||
		(notify.GetMethod() != "" && !strings.EqualFold(notify.GetMethod(), "POST")) {
		return nil, fmt.Errorf("invalid HTTP callback")
	}
	if strings.TrimSpace(req.App) == "" || strings.TrimSpace(req.Name) == "" || !utils.IsValidCronExpr(req.Cron) {
		return nil, fmt.Errorf("app, name and a valid cron expression are required")
	}
	param, err := json.Marshal(req.NotifyHTTPParam)
	if err != nil {
		return nil, err
	}
	timer, err := s.timerUC.CreateTimer(ctx, &biz.Timer{
		App:             req.App,
		Name:            req.Name,
		Status:          constant.Unabled.ToInt(),
		Cron:            req.Cron,
		NotifyHTTPParam: string(param),
	})
	if err != nil {
		return nil, err
	}
	return &pb.CreateTimerReply{Code: 0, Message: "ok", Data: &pb.CreateTimerReplyData{
		TimerId: timer.TimerId,
	}}, nil
}
func (s *CrontsService) EnableTimer(ctx context.Context, req *pb.EnableTimerRequest) (*pb.EnableTimerReply, error) {

	err := s.timerUC.EnableTimer(ctx, req.GetApp(), req.GetTimerId())
	if err != nil {
		return nil, err
	}
	return &pb.EnableTimerReply{Code: 0, Message: "ok"}, nil
}

func (s *CrontsService) Dashboard(ctx context.Context, query biz.DashboardQuery) (*biz.Dashboard, error) {
	return s.timerUC.Dashboard(ctx, query)
}

func (s *CrontsService) PauseTimer(ctx context.Context, app string, id int64) error {
	return s.timerUC.PauseTimer(ctx, app, id)
}
