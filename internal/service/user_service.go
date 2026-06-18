package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"user-api/internal/models"
	"user-api/internal/repository"
)

var ErrUserNotFound = repository.ErrUserNotFound

var ErrInvalidDOB = errors.New("invalid date of birth")

type UserService struct {
	repo repository.UserRepository
	now  func() time.Time
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{
		repo: repo,
		now:  time.Now,
	}
}

func CalculateAge(dob time.Time, now time.Time) int {
	age := now.Year() - dob.Year()
	if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}
	return age
}

func parseDOB(dobStr string) (time.Time, error) {
	dob, err := time.Parse("2006-01-02", dobStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: %v", ErrInvalidDOB, err)
	}
	if dob.After(time.now()){
		return time.Time{},errors.New("date of birth cannot be in the future ")
	}
	return dob, nil
}

func formatDOB(t time.Time) string {
	return t.Format("2006-01-02")
}

func (s *UserService) CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.UserResponse, error) {
	dob, err := parseDOB(req.DOB)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.Create(ctx, req.Name, dob)
	if err != nil {
		return nil, err
	}

	return &models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  formatDOB(user.DOB),
	}, nil
}

func (s *UserService) GetUserByID(ctx context.Context, id int64) (*models.UserWithAgeResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return toUserWithAge(user, s.now()), nil
}

func (s *UserService) UpdateUser(ctx context.Context, id int64, req models.UpdateUserRequest) (*models.UserResponse, error) {
	dob, err := parseDOB(req.DOB)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.Update(ctx, id, req.Name, dob)
	if err != nil {
		return nil, err
	}

	return &models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  formatDOB(user.DOB),
	}, nil
}

func (s *UserService) DeleteUser(ctx context.Context, id int64) error {
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func (s *UserService) ListAllUsers(ctx context.Context) ([]models.UserWithAgeResponse, error) {
	users, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	now := s.now()
	result := make([]models.UserWithAgeResponse, 0, len(users))
	for _, u := range users {
		result = append(result, *toUserWithAge(&u, now))
	}
	return result, nil
}

func (s *UserService) ListUsersPaginated(ctx context.Context, page, limit int) (*models.PaginatedUsersResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	offset := (page - 1) * limit
	users, err := s.repo.ListPaginated(ctx, int32(limit), int32(offset))
	if err != nil {
		return nil, err
	}

	total, err := s.repo.Count(ctx)
	if err != nil {
		return nil, err
	}

	now := s.now()
	data := make([]models.UserWithAgeResponse, 0, len(users))
	for _, u := range users {
		data = append(data, *toUserWithAge(&u, now))
	}

	return &models.PaginatedUsersResponse{
		Data:       data,
		Page:       page,
		Limit:      limit,
		TotalCount: total,
	}, nil
}

func toUserWithAge(user *repository.User, now time.Time) *models.UserWithAgeResponse {
	return &models.UserWithAgeResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  formatDOB(user.DOB),
		Age:  CalculateAge(user.DOB, now),
	}
}
