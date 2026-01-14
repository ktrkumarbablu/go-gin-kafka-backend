package grpc

import (
	"context"

	"ktrkumarbablu/go-gin-kafka-backend/internal/service"
	pb "ktrkumarbablu/go-gin-kafka-backend/proto"
)

type Server struct {
	pb.UnimplementedJobServiceServer
	svc *service.JobService
}

func NewServer(svc *service.JobService) *Server {
	return &Server{svc: svc}
}

func (s *Server) SubmitJob(ctx context.Context, req *pb.SubmitJobRequest) (*pb.SubmitJobResponse, error) {
	job, err := s.svc.SubmitJob(ctx, req.Type, req.Payload)
	if err != nil {
		return &pb.SubmitJobResponse{
			Message: "Unable to process your request",
			Status:  "FAILED",
		}, nil // Return nil error so client gets the response message, or return err if strict gRPC err needed
	}

	return &pb.SubmitJobResponse{
		Id:      uint32(job.ID),
		Status:  string(job.Status),
		Message: "Job submitted successfully",
	}, nil
}

func (s *Server) GetJobStatus(ctx context.Context, req *pb.GetJobStatusRequest) (*pb.GetJobStatusResponse, error) {
	job, err := s.svc.GetJob(ctx, uint(req.Id))
	if err != nil {
		return nil, err
	}

	return &pb.GetJobStatusResponse{
		Id:        uint32(job.ID),
		Status:    string(job.Status),
		Type:      job.Type,
		CreatedAt: job.CreatedAt.String(),
	}, nil
}
