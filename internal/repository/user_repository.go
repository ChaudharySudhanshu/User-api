package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"user-api/db/sqlc"
)

var ErrUserNotFound = errors.New("user not found")

type User struct {
	ID   int64
	Name string
	DOB  time.Time
}

type UserRepository interface {
	Create(ctx context.Context, name string, dob time.Time) (*User, error)
	GetByID(ctx context.Context, id int64) (*User, error)
	Update(ctx context.Context, id int64, name string, dob time.Time) (*User, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]User, error)
	ListPaginated(ctx context.Context, limit, offset int32) ([]User, error)
	Count(ctx context.Context) (int64, error)
}

type userRepository struct {
	queries *db.Queries
}

func NewUserRepository(queries *db.Queries) UserRepository {
	return &userRepository{queries: queries}
}

func toUser(u db.User) User {
	return User{
		ID:   int64(u.ID),
		Name: u.Name,
		DOB:  u.Dob,
	}
}

func (r *userRepository) Create(ctx context.Context, name string, dob time.Time) (*User, error) {
	u, err := r.queries.CreateUser(ctx, db.CreateUserParams{
		Name: name,
		Dob:  dob,
	})
	if err != nil {
		return nil, err
	}
	user := toUser(u)
	return &user, nil
}

func (r *userRepository) GetByID(ctx context.Context, id int64) (*User, error) {
	u, err := r.queries.GetUserByID(ctx, int32(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	user := toUser(u)
	return &user, nil
}

func (r *userRepository) Update(ctx context.Context, id int64, name string, dob time.Time) (*User, error) {
	u, err := r.queries.UpdateUser(ctx, db.UpdateUserParams{
		ID:   int32(id),
		Name: name,
		Dob:  dob,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	user := toUser(u)
	return &user, nil
}

func (r *userRepository) Delete(ctx context.Context, id int64) error {
	err := r.queries.DeleteUser(ctx, int32(id))
	if err != nil {
		return err
	}
	return nil
}

func (r *userRepository) List(ctx context.Context) ([]User, error) {
	users, err := r.queries.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	return mapUsers(users), nil
}

func (r *userRepository) ListPaginated(ctx context.Context, limit, offset int32) ([]User, error) {
	users, err := r.queries.ListUsersPaginated(ctx, db.ListUsersPaginatedParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	return mapUsers(users), nil
}

func (r *userRepository) Count(ctx context.Context) (int64, error) {
	return r.queries.CountUsers(ctx)
}

func mapUsers(users []db.User) []User {
	result := make([]User, 0, len(users))
	for _, u := range users {
		result = append(result, toUser(u))
	}
	return result
}

func IsNotFound(err error) bool {
	return errors.Is(err, ErrUserNotFound)
}

func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}
