package repository

import (
	"context"
	"time"

	"user/db/sqlc"
)

type UserRepository struct {
	Q *sqlc.Queries
}

func NewUserRepository(q *sqlc.Queries) *UserRepository {
	return &UserRepository{Q: q}
}

func (r *UserRepository) Create(ctx context.Context, name string, dob time.Time) error {
	_, err := r.Q.CreateUser(ctx, sqlc.CreateUserParams{
		Name: name,
		Dob:  dob,
	})
	return err
}
