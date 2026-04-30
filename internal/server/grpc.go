package server

import (
	"context"
	"fmt"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"

	"config_analyzer/gen/proto"
	"config_analyzer/internal/analyzer"
	"config_analyzer/internal/model"
)

type grpcServer struct {
	proto.UnimplementedAnalyzerServiceServer
	analyzer *analyzer.Analyzer
}

func StartGRPCServer(addr string) error {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	s := grpc.NewServer()
	proto.RegisterAnalyzerServiceServer(s, &grpcServer{
		analyzer: analyzer.New(),
	})
	reflection.Register(s)

	fmt.Printf("gRPC запущен на порту: %s\n", addr)
	return s.Serve(lis)
}

func (s *grpcServer) Analyze(ctx context.Context, req *proto.AnalyzeRequest) (*proto.AnalyzeResponse, error) {
	modelProblems, err := s.analyzer.AnalyzeBytes([]byte(req.Config))
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "ошибка парсинга: %v", err)
	}

	resp := &proto.AnalyzeResponse{
		Count: int32(len(modelProblems)),
	}
	for _, p := range modelProblems {
		resp.Problems = append(resp.Problems, modelProblemToProto(p))
	}
	return resp, nil
}

func modelProblemToProto(p model.Problem) *proto.Problem {
	return &proto.Problem{
		Severity:       string(p.Severity),
		RuleName:       p.RuleName,
		Field:          p.Field,
		Value:          p.Value,
		Description:    p.Description,
		Recommendation: p.Recommendation,
	}
}
