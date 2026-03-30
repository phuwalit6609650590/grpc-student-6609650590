package main

import (
	"context"
	"log"
	"net"

	pb "grpc-student/studentpb"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedStudentServiceServer
}

func (s *server) GetStudent(ctx context.Context, req *pb.StudentRequest) (*pb.StudentResponse, error) {

	log.Printf("Received request for student ID: %d", req.Id)

	// Mock data
	return &pb.StudentResponse{
		Id:    req.Id,
		Name:  "Alice Johnson",
		Major: "Computer Science",
		Email: "alice@university.com",
		Phone: "012-345-6789",
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterStudentServiceServer(grpcServer, &server{})

	log.Println("gRPC Server running on port 50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

func (s *server) ListStudents(ctx context.Context, req *pb.Empty) (*pb.StudentListResponse, error) {

	log.Println("Received request to list all students")

	// Mock data สำหรับนักศึกษาหลายคน
	mockStudents := []*pb.StudentResponse{
		{
			Id:    101,
			Name:  "Alice Johnson",
			Major: "Computer Science",
			Email: "alice@university.com",
			Phone: "012-345-6789",
		},
		{
			Id:    102,
			Name:  "Bob Smith",
			Major: "Mathematics",
			Email: "bob@university.com",
			Phone: "112-345-6789",
		},
		{
			Id:    103,
			Name:  "Charlie Brown",
			Major: "Physics",
			Email: "charlie@university.com",
			Phone: "212-345-6789",
		},
	}

	return &pb.StudentListResponse{
		Student: mockStudents,
	}, nil
}
