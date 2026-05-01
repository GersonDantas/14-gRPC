package service

import (
	"github.com/gersondantas/14-gRPC/internal/pb"
	"github.com/gersondantas/14-gRPC/internal/database"
)

type CategoryService struct {
	pb.UnimplementedCategoryServiceServer
	Category *database.Category
}
