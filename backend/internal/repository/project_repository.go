package repository

import (
	"context"
	"fmt"
	"taskflow/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Project struct {
	ID          uuid.UUID
	Name        string
	Description *string
	OwnerID     uuid.UUID
}

type ProjectRepository struct {
	db *pgxpool.Pool
}

func NewProjectRepository(db *pgxpool.Pool) *ProjectRepository {
	return &ProjectRepository{db: db}
}

func (r *ProjectRepository) Create(ctx context.Context, p Project) error {
	query := `
		INSERT INTO projects (id, name, description, owner_id)
		VALUES ($1, $2, $3, $4)
	`

	rows, err := r.db.Exec(ctx, query,
		p.ID,
		p.Name,
		p.Description,
		p.OwnerID,
	)

	if rows.RowsAffected() > 0 {
		return models.ErrNotFound
	}

	return err
}

func (r *ProjectRepository) GetByOwner(ctx context.Context, ownerID string) ([]Project, error) {
	query := `
		SELECT id, name, description, owner_id
		FROM projects
		WHERE owner_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []Project

	for rows.Next() {
		var p Project
		err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Description,
			&p.OwnerID,
		)
		if err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}

	return projects, nil
}

func (r *ProjectRepository) GetByID(ctx context.Context, id string) (*Project, error) {
	query := `
		SELECT id, name, description, owner_id
		FROM projects
		WHERE id = $1
	`

	var p Project

	err := r.db.QueryRow(ctx, query, id).Scan(
		&p.ID,
		&p.Name,
		&p.Description,
		&p.OwnerID,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, models.ErrNotFound
		}
		return nil, err
	}

	return &p, nil
}

func (r *ProjectRepository) UpdatePartial(ctx context.Context, id string, name *string, desc *string) error {
	query := "UPDATE projects SET "
	args := []interface{}{}
	argPos := 1

	if name != nil {
		query += "name = $" + fmt.Sprint(argPos)
		args = append(args, *name)
		argPos++
	}

	if desc != nil {
		if len(args) > 0 {
			query += ", "
		}
		query += "description = $" + fmt.Sprint(argPos)
		args = append(args, *desc)
		argPos++
	}

	query += " WHERE id = $" + fmt.Sprint(argPos)
	args = append(args, id)

	_, err := r.db.Exec(ctx, query, args...)
	return err
}

func (r *ProjectRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM projects WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}
