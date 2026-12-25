package client

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ouqiang/gocron/internal/modules/logger"
	"github.com/ouqiang/gocron/internal/modules/rpc/grpcpool"
	pb "github.com/ouqiang/gocron/internal/modules/rpc/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var errUnavailable = errors.New("无法连接远程服务器")

func Exec(ip string, port int, taskReq *pb.TaskRequest) (string, error) {
	return ExecContext(context.Background(), ip, port, taskReq)
}

func ExecContext(parent context.Context, ip string, port int, taskReq *pb.TaskRequest) (output string, err error) {
	defer func() {
		if e := recover(); e != nil {
			logger.Error("panic#rpc/client.go:Exec#", e)
			err = errors.New("RPC 任务执行异常")
		}
	}()
	if err := parent.Err(); err != nil {
		return "", err
	}
	addr := fmt.Sprintf("%s:%d", ip, port)
	c, err := grpcpool.Pool.Get(addr)
	if err != nil {
		return "", err
	}
	// 多台主机会共享同一请求，超时上限只在本地计算。
	timeout := taskReq.Timeout
	if timeout <= 0 || timeout > 86400 {
		timeout = 86400
	}
	ctx, cancel := context.WithTimeout(parent, time.Duration(timeout)*time.Second)
	defer cancel()

	resp, err := c.Run(ctx, taskReq)
	if err != nil {
		return parseGRPCError(err)
	}

	if resp.Error == "" {
		return resp.Output, nil
	}

	return resp.Output, errors.New(resp.Error)
}

func parseGRPCError(err error) (string, error) {
	switch status.Code(err) {
	case codes.Unavailable:
		return "", errUnavailable
	case codes.DeadlineExceeded:
		return "", errors.New("执行超时, 强制结束")
	case codes.Canceled:
		return "", errors.New("手动停止")
	}
	return "", err
}
