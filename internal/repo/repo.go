package repo

import (
	"context"
	"fmt"
	"io/ioutil"
	"path/filepath"
	"sixthOne/internal/dto"
	"time"

	"github.com/rs/zerolog"
	"github.com/wb-go/wbf/dbpg"
	"sixthOne/internal/models"
)

type Repository interface {
	CreateTransaction(ctx context.Context, tx *models.Transaction) (int64, error)
	GetTransactions(ctx context.Context, f TransactionFilter) ([]models.Transaction, error)
	UpdateTransaction(ctx context.Context, tx *models.Transaction) error
	DeleteTransaction(ctx context.Context, id int64) error
	GetTransactionAnalytics(ctx context.Context, f TransactionFilter) (*dto.AnalyticsResponse, error)
	MigrateUp(migrationsDir string) error
	MigrateDown(migrationsDir string) error
}

type repository struct {
	db  *dbpg.DB
	log *zerolog.Logger
}

func NewRepository(db *dbpg.DB, log *zerolog.Logger) (Repository, error) {
	if db == nil {
		return nil, fmt.Errorf("db cannot be nil")
	}
	if err := db.Master.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping DB: %w", err)
	}
	return &repository{db: db, log: log}, nil
}

func (r *repository) MigrateUp(migrationsDir string) error {
	files, err := filepath.Glob(filepath.Join(migrationsDir, "*.up.sql"))
	if err != nil {
		return fmt.Errorf("failed to read migration files: %w", err)
	}

	for _, file := range files {
		sqlBytes, err := ioutil.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", file, err)
		}

		if _, err := r.db.ExecContext(context.Background(), string(sqlBytes)); err != nil {
			return fmt.Errorf("failed to apply migration %s: %w", file, err)
		}
	}

	return nil
}

func (r *repository) MigrateDown(migrationsDir string) error {
	files, err := filepath.Glob(filepath.Join(migrationsDir, "*.down.sql"))
	if err != nil {
		return fmt.Errorf("failed to read rollback files: %w", err)
	}

	for _, file := range files {
		sqlBytes, err := ioutil.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read rollback file %s: %w", file, err)
		}

		if _, err := r.db.ExecContext(context.Background(), string(sqlBytes)); err != nil {
			return fmt.Errorf("failed to rollback migration %s: %w", file, err)
		}
	}

	return nil
}

func (r *repository) CreateTransaction(ctx context.Context, tx *models.Transaction) (int64, error) {
	query := `
		INSERT INTO transactions (type, category, amount, date, note, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`

	row := r.db.QueryRowContext(ctx, query,
		tx.Type,
		tx.Category,
		tx.Amount,
		tx.Date,
		tx.Note,
		tx.CreatedAt,
		tx.UpdatedAt,
	)

	var id int64
	if err := row.Scan(&id); err != nil {
		r.log.Error().Err(err).Msg("failed to insert transaction")
		return 0, fmt.Errorf("failed to insert transaction: %w", err)
	}

	return id, nil
}

type TransactionFilter struct {
	Type      *string
	Category  *string
	FromDate  *time.Time
	ToDate    *time.Time
	MinAmount *int
	MaxAmount *int
}

func (r *repository) GetTransactions(ctx context.Context, f TransactionFilter) ([]models.Transaction, error) {
	query := "SELECT id, type, category, amount, date, note, created_at, updated_at FROM transactions WHERE 1=1"
	args := []interface{}{}
	argIdx := 1

	if f.Type != nil {
		query += fmt.Sprintf(" AND type = $%d", argIdx)
		args = append(args, *f.Type)
		argIdx++
	}
	if f.Category != nil {
		query += fmt.Sprintf(" AND category = $%d", argIdx)
		args = append(args, *f.Category)
		argIdx++
	}
	if f.FromDate != nil {
		query += fmt.Sprintf(" AND date >= $%d", argIdx)
		args = append(args, *f.FromDate)
		argIdx++
	}
	if f.ToDate != nil {
		query += fmt.Sprintf(" AND date <= $%d", argIdx)
		args = append(args, *f.ToDate)
		argIdx++
	}
	if f.MinAmount != nil {
		query += fmt.Sprintf(" AND amount >= $%d", argIdx)
		args = append(args, *f.MinAmount)
		argIdx++
	}
	if f.MaxAmount != nil {
		query += fmt.Sprintf(" AND amount <= $%d", argIdx)
		args = append(args, *f.MaxAmount)
		argIdx++
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(&t.ID, &t.Type, &t.Category, &t.Amount, &t.Date, &t.Note, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, t)
	}

	return result, nil
}
func (r *repository) UpdateTransaction(ctx context.Context, tx *models.Transaction) error {
	query := `
		UPDATE transactions
		SET type = $1,
			category = $2,
			amount = $3,
			date = $4,
			note = $5,
			updated_at = $6
		WHERE id = $7
	`

	res, err := r.db.ExecContext(ctx, query,
		tx.Type,
		tx.Category,
		tx.Amount,
		tx.Date,
		tx.Note,
		tx.UpdatedAt,
		tx.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update transaction: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("transaction with id %d not found", tx.ID)
	}

	return nil
}
func (r *repository) DeleteTransaction(ctx context.Context, id int64) error {
	query := `DELETE FROM transactions WHERE id = $1`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete transaction: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("transaction with id %d not found", id)
	}

	return nil
}

func (r *repository) GetTransactionAnalytics(ctx context.Context, f TransactionFilter) (*dto.AnalyticsResponse, error) {
	query := `
		SELECT
			COALESCE(SUM(
				CASE WHEN type='income' THEN amount ELSE -amount END
			), 0) AS total_sum,
			COALESCE(AVG(
				CASE WHEN type='income' THEN amount ELSE -amount END
			), 0) AS average,
			COUNT(*) AS count,
			COALESCE(PERCENTILE_CONT(0.5) WITHIN GROUP (
				ORDER BY CASE WHEN type='income' THEN amount ELSE -amount END
			), 0) AS median,
			COALESCE(PERCENTILE_CONT(0.9) WITHIN GROUP (
				ORDER BY CASE WHEN type='income' THEN amount ELSE -amount END
			), 0) AS percentile90
		FROM transactions
		WHERE 1=1
	`
	args := []interface{}{}
	argIdx := 1

	if f.Type != nil {
		query += fmt.Sprintf(" AND type = $%d", argIdx)
		args = append(args, *f.Type)
		argIdx++
	}
	if f.Category != nil {
		query += fmt.Sprintf(" AND category = $%d", argIdx)
		args = append(args, *f.Category)
		argIdx++
	}

	if f.FromDate != nil {
		query += fmt.Sprintf(" AND date >= $%d", argIdx)
		args = append(args, *f.FromDate)
		argIdx++
	}
	if f.ToDate != nil {
		query += fmt.Sprintf(" AND date <= $%d", argIdx)
		args = append(args, *f.ToDate)
		argIdx++
	}

	if f.MinAmount != nil {
		query += fmt.Sprintf(" AND ABS(amount) >= $%d", argIdx)
		args = append(args, *f.MinAmount)
		argIdx++
	}
	if f.MaxAmount != nil {
		query += fmt.Sprintf(" AND ABS(amount) <= $%d", argIdx)
		args = append(args, *f.MaxAmount)
		argIdx++
	}
	fmt.Println(args)
	row := r.db.QueryRowContext(ctx, query, args...)

	var resp dto.AnalyticsResponse
	if err := row.Scan(&resp.TotalSum, &resp.Average, &resp.Count, &resp.Median, &resp.Percentile90); err != nil {
		return nil, fmt.Errorf("failed to scan analytics: %w", err)
	}

	return &resp, nil
}
