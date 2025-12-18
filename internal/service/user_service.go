package service

import (
	"context"
	"go-user-api/db/sqlc"
	"go-user-api/internal/models"
	"time"
)

type UserService struct {
	repo *db.Queries
}

func NewUserService(repo *db.Queries) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(ctx context.Context, name string, dobStr string) (models.UserResponse, error) {
	dob, err := time.Parse("2006-01-02", dobStr)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.CreateUser(ctx, db.CreateUserParams{
		Name: name,
		Dob:  dob,
	})
	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Format("2006-01-02"),
		Age:  models.CalculateAge(user.Dob),
	}, nil
}

func (s *UserService) GetUser(ctx context.Context, id int32) (models.UserResponse, error) {
	u, err := s.repo.GetUser(ctx, id)
	if err != nil {
		return models.UserResponse{}, err
	}
	return models.UserResponse{
		ID:   u.ID,
		Name: u.Name,
		DOB:  u.Dob.Format("2006-01-02"),
		Age:  models.CalculateAge(u.Dob),
	}, nil
}

func (s *UserService) ListUsers(ctx context.Context) ([]models.UserResponse, error) {
	users, err := s.repo.ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	res := []models.UserResponse{}
	for _, u := range users {
		res = append(res, models.UserResponse{
			ID:   u.ID,
			Name: u.Name,
			DOB:  u.Dob.Format("2006-01-02"),
			Age:  models.CalculateAge(u.Dob),
		})
	}
	return res, nil
}
func (s *UserService) UpdateUser(ctx context.Context, id int32, name string, dobStr string) (models.UserResponse, error) {
	dob, err := time.Parse("2006-01-02", dobStr)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.UpdateUser(ctx, db.UpdateUserParams{
		ID:   id,
		Name: name,
		Dob:  dob,
	})
	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Format("2006-01-02"),
		Age:  models.CalculateAge(user.Dob),
	}, nil
}

func (s *UserService) DeleteUser(ctx context.Context, id int32) error {
	return s.repo.DeleteUser(ctx, id)
}