package business

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		pool: pool,
	}
}

func (r *Repository) List(ctx context.Context) ([]Business, error) {
	sql := `
		SELECT id, name, city, street, building_number, apartment_number, comment, created_at
		FROM businesses
		ORDER by id
	`
	rows, err := r.pool.Query(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("query businesses: %w", err)
	}
	defer rows.Close()

	businesses := []Business{}
	for rows.Next() {
		var b Business
		if err := rows.Scan(
			&b.ID,
			&b.Name,
			&b.Address.City,
			&b.Address.Street,
			&b.Address.BuildingNumber,
			&b.Address.ApartmentNumber,
			&b.Address.Comment,
			&b.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan business: %w", err)
		}
		businesses = append(businesses, b)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read businesses: %w", err)
	}

	return businesses, nil
}
