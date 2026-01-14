package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ktrkumarbablu/go-gin-kafka-backend/internal/config"
	"ktrkumarbablu/go-gin-kafka-backend/internal/db"
	grpcHandler "ktrkumarbablu/go-gin-kafka-backend/internal/grpc"
	httpHandler "ktrkumarbablu/go-gin-kafka-backend/internal/http"
	"ktrkumarbablu/go-gin-kafka-backend/internal/queue"
	"ktrkumarbablu/go-gin-kafka-backend/internal/repository/postgres"
	"ktrkumarbablu/go-gin-kafka-backend/internal/service"

	"ktrkumarbablu/go-gin-kafka-backend/internal/worker"
	pb "ktrkumarbablu/go-gin-kafka-backend/proto"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// 1. Config
	cfg := config.LoadConfig()

	// 3. Database
	dbConn := db.InitDB(cfg)

	// Seed default roles
	db.SeedDefaultRoles(dbConn)

	// Seed default security questions
	db.SeedSecurityQuestions(dbConn)

	// Repositories
	repo := postgres.NewJobRepositoryPG(dbConn)
	roleRepo := postgres.NewRoleRepositoryPG(dbConn)
	userRepo := postgres.NewUserRepositoryPG(dbConn)
	userDetailsRepo := postgres.NewUserDetailsRepositoryPG(dbConn)
	userSecurityRepo := postgres.NewUserSecurityRepositoryPG(dbConn)
	securityQuestionRepo := postgres.NewSecurityQuestionRepositoryPG(dbConn)
	userSecurityAnswerRepo := postgres.NewUserSecurityAnswerRepositoryPG(dbConn)

	// 4. Worker/Queue
	processor := worker.NewProcessor(repo)
	var q queue.JobQueue
	if cfg.UseKafka {
		q = queue.NewKafkaQueue(cfg, processor)
	} else {
		q = queue.NewMemoryQueue(cfg, processor)
	}

	// Start Queue/Workers
	if err := q.Start(context.Background()); err != nil {
		log.Fatalf("Failed to start queue: %v", err)
	}

	// 5. Service
	svc := service.NewJobService(repo, q)
	roleSvc := service.NewRoleService(roleRepo)
	userSvc := service.NewUserService(userRepo, userDetailsRepo, userSecurityRepo, cfg)
	securityQuestionSvc := service.NewSecurityQuestionService(securityQuestionRepo, userSecurityAnswerRepo)

	// 6. HTTP Server
	httpSrv := startHTTPServer(cfg, svc, roleSvc, userSvc, securityQuestionSvc)

	// 7. gRPC Server
	grpcSrv := startGRPCServer(cfg, svc)

	// 8. Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down servers...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpSrv.Shutdown(ctx); err != nil {
		log.Fatal("HTTP Server forced to shutdown:", err)
	}
	grpcSrv.GracefulStop()
	q.Stop()

	log.Println("Server exiting")
}

func startHTTPServer(cfg *config.Config, svc *service.JobService, roleSvc *service.RoleService, userSvc *service.UserService, securityQuestionSvc *service.SecurityQuestionService) *http.Server {
	r := gin.Default()
	h := httpHandler.NewHandler(svc, roleSvc, userSvc, securityQuestionSvc)
	h.RegisterRoutes(r)

	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: r,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()
	log.Printf("HTTP Server started on :%s", cfg.ServerPort)
	return srv
}

func startGRPCServer(cfg *config.Config, svc *service.JobService) *grpc.Server {
	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()

	// Register Service
	pb.RegisterJobServiceServer(s, grpcHandler.NewServer(svc))
	reflection.Register(s)

	go func() {
		if err := s.Serve(lis); err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
	}()
	log.Printf("gRPC Server started on :%s", cfg.GRPCPort)
	return s
}
