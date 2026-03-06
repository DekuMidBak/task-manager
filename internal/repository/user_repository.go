package repository

import (
	"context"

	"github.com/DekuMidBak/task-manager/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *models.Users) error {
	query := `INSERT INTO users (username, role) VALUES ($1, $2) RETURNING id, created_at`
	return r.db.QueryRow(ctx, query, user.Username, user.Role).Scan(&user.Id, &user.CreatedAt)
}

func (r *UserRepository) GetByID(ctx context.Context, id int) (*models.Users, error) {
	query := `SELECT id, username, role, created_at FROM users WHERE id=$1`
	user := &models.Users{}
	err := r.db.QueryRow(ctx, query, id).Scan(&user.Id, &user.Username, &user.Role, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*models.Users, error) {
	query := `SELECT id, username, role, created_at FROM users WHERE username=$1`
	user := &models.Users{}
	err := r.db.QueryRow(ctx, query, username).Scan(&user.Id, &user.Username, &user.Role, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) GetAll(ctx context.Context) ([]*models.Users, error) {
	query := `SELECT id, username, role, created_at FROM users ORDER BY id`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []*models.Users{}
	for rows.Next() {
		user := &models.Users{}
		if err := rows.Scan(&user.Id, &user.Username, &user.Role, &user.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func (r *UserRepository) Update(ctx context.Context, user *models.Users) (*models.Users, error) {
	query := `UPDATE users SET username=$1, role=$2 WHERE id=$3 RETURNING id, username, role, created_at`
	updated := &models.Users{}
	err := r.db.QueryRow(ctx, query, user.Username, user.Role, user.Id).Scan(&updated.Id, &updated.Username, &updated.Role, &updated.CreatedAt)
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (r *UserRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM users WHERE id=$1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}
