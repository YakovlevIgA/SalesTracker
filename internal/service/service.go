package service

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"sixthOne/internal/dto"
	"sixthOne/internal/models"
	"sixthOne/internal/repo"
	"sixthOne/pkg/validator"

	"github.com/rs/zerolog"
	"github.com/wb-go/wbf/ginext"
)

type Service interface {
	CreateTransaction(ctx *ginext.Context)
	GetTransactions(ctx *ginext.Context)
	UpdateTransaction(ctx *ginext.Context)
	DeleteTransaction(ctx *ginext.Context)
	GetAnalytics(ctx *ginext.Context)
}

type service struct {
	repo repo.Repository
	log  *zerolog.Logger
}

func NewService(repo repo.Repository, logger *zerolog.Logger) Service {
	return &service{
		repo: repo,
		log:  logger,
	}
}

func (s *service) CreateTransaction(ctx *ginext.Context) {
	var req dto.CreateTransactionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		s.log.Error().Err(err).Msg("failed to parse create transaction request")
		dto.BadResponseError(ctx, dto.FieldIncorrect, "Invalid JSON format")
		return
	}

	if verr := validator.Validate(ctx, req); verr != nil {
		s.log.Error().Msgf("validation failed: %v", verr)
		dto.BadResponseError(ctx, dto.FieldIncorrect, fmt.Sprintf("%v", verr))
		return
	}

	tx := &models.Transaction{
		Type:      req.Type,
		Category:  req.Category,
		Amount:    req.Amount,
		Date:      req.Date,
		Note:      req.Note,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	id, err := s.repo.CreateTransaction(ctx, tx)
	if err != nil {
		s.log.Error().Err(err).Msg("failed to create transaction in DB")
		dto.InternalServerError(ctx)
		return
	}

	tx.ID = id
	dto.SuccessCreatedResponse(ctx, dto.TransactionResponse{
		ID:        tx.ID,
		Type:      tx.Type,
		Category:  tx.Category,
		Amount:    tx.Amount,
		Date:      tx.Date,
		Note:      tx.Note,
		CreatedAt: tx.CreatedAt,
		UpdatedAt: tx.UpdatedAt,
	})
}

func (s *service) GetTransactions(ctx *ginext.Context) {
	typeFilter := ctx.Query("type")
	categoryFilter := ctx.Query("category")
	fromDate := ctx.Query("from")
	toDate := ctx.Query("to")
	minAmount := ctx.Query("min_amount")
	maxAmount := ctx.Query("max_amount")

	var filters repo.TransactionFilter

	if typeFilter != "" {
		if typeFilter != "income" && typeFilter != "expense" {
			dto.BadResponseError(ctx, dto.FieldIncorrect, "Invalid type filter")
			return
		}
		filters.Type = &typeFilter
	}

	if categoryFilter != "" {
		filters.Category = &categoryFilter
	}

	if fromDate != "" {
		t, err := time.Parse("2006-01-02", fromDate)
		if err != nil {
			dto.BadResponseError(ctx, dto.FieldBadFormat, "from date")
			return
		}
		filters.FromDate = &t
	}

	if toDate != "" {
		t, err := time.Parse("2006-01-02", toDate)
		if err != nil {
			dto.BadResponseError(ctx, dto.FieldBadFormat, "to date")
			return
		}
		filters.ToDate = &t
	}

	if minAmount != "" {
		val, err := strconv.Atoi(minAmount)
		if err != nil {
			dto.BadResponseError(ctx, dto.FieldBadFormat, "min_amount")
			return
		}
		filters.MinAmount = &val
	}

	if maxAmount != "" {
		val, err := strconv.Atoi(maxAmount)
		if err != nil {
			dto.BadResponseError(ctx, dto.FieldBadFormat, "max_amount")
			return
		}
		filters.MaxAmount = &val
	}

	transactions, err := s.repo.GetTransactions(ctx, filters)
	if err != nil {
		s.log.Error().Err(err).Msg("failed to get transactions")
		dto.InternalServerError(ctx)
		return
	}

	resp := make([]dto.TransactionResponse, 0, len(transactions))
	for _, t := range transactions {
		resp = append(resp, dto.TransactionResponse{
			ID:        t.ID,
			Type:      t.Type,
			Category:  t.Category,
			Amount:    t.Amount,
			Date:      t.Date,
			Note:      t.Note,
			CreatedAt: t.CreatedAt,
			UpdatedAt: t.UpdatedAt,
		})
	}

	dto.SuccessResponse(ctx, resp)
}

func (s *service) UpdateTransaction(ctx *ginext.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		dto.FieldBadFormatError(ctx, "id")
		return
	}

	var req dto.CreateTransactionRequest
	if err := ctx.BindJSON(&req); err != nil {
		dto.FieldBadFormatError(ctx, "body")
		return
	}

	transaction := models.Transaction{
		ID:        id,
		Type:      req.Type,
		Category:  req.Category,
		Amount:    req.Amount,
		Date:      req.Date,
		Note:      req.Note,
		UpdatedAt: time.Now(),
	}

	if err := s.repo.UpdateTransaction(context.Background(), &transaction); err != nil {
		if strings.Contains(err.Error(), "not found") {
			dto.BadResponseError(ctx, "NOT_FOUND", fmt.Sprintf("Transaction with id %d not found", id))
			return
		}
		s.log.Error().Err(err).Msg("failed to update transaction")
		dto.InternalServerError(ctx)
		return
	}

	dto.SuccessResponse(ctx, dto.TransactionResponse{
		ID:        transaction.ID,
		Type:      transaction.Type,
		Category:  transaction.Category,
		Amount:    transaction.Amount,
		Date:      transaction.Date,
		Note:      transaction.Note,
		CreatedAt: transaction.CreatedAt,
		UpdatedAt: transaction.UpdatedAt,
	})
}

func (s *service) DeleteTransaction(ctx *ginext.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		dto.FieldBadFormatError(ctx, "id")
		return
	}

	err = s.repo.DeleteTransaction(context.Background(), id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			dto.BadResponseError(ctx, "NOT_FOUND", fmt.Sprintf("Transaction with id %d not found", id))
			return
		}
		s.log.Error().Err(err).Msg("failed to delete transaction")
		dto.InternalServerError(ctx)
		return
	}

	dto.SuccessResponse(ctx, map[string]string{"status": "deleted"})
}
func (s *service) GetAnalytics(ctx *ginext.Context) {
	fromDateStr := ctx.Query("from")
	toDateStr := ctx.Query("to")
	typeFilter := ctx.Query("type")
	categoryFilter := ctx.Query("category")
	minAmountStr := ctx.Query("min_amount")
	maxAmountStr := ctx.Query("max_amount")

	var fromDate, toDate *time.Time
	if fromDateStr != "" {
		t, err := time.Parse("2006-01-02", fromDateStr)
		if err != nil {
			dto.BadResponseError(ctx, dto.FieldBadFormat, "from")
			return
		}
		fromDate = &t
	}
	if toDateStr != "" {
		t, err := time.Parse("2006-01-02", toDateStr)
		if err != nil {
			dto.BadResponseError(ctx, dto.FieldBadFormat, "to")
			return
		}
		toDate = &t
	}

	if typeFilter != "" && typeFilter != "income" && typeFilter != "expense" {
		dto.BadResponseError(ctx, dto.FieldIncorrect, "Invalid type filter")
		return
	}

	filter := repo.TransactionFilter{
		Type:     nil,
		Category: nil,
		FromDate: fromDate,
		ToDate:   toDate,
	}

	if typeFilter != "" {
		filter.Type = &typeFilter
	}
	if categoryFilter != "" {
		filter.Category = &categoryFilter
	}

	if minAmountStr != "" {
		val, err := strconv.Atoi(minAmountStr)
		if err != nil {
			dto.BadResponseError(ctx, dto.FieldBadFormat, "min_amount")
			return
		}
		filter.MinAmount = &val
	}
	if maxAmountStr != "" {
		val, err := strconv.Atoi(maxAmountStr)
		if err != nil {
			dto.BadResponseError(ctx, dto.FieldBadFormat, "max_amount")
			return
		}
		filter.MaxAmount = &val
	}

	resp, err := s.repo.GetTransactionAnalytics(ctx, filter)
	if err != nil {
		s.log.Error().Err(err).Msg("failed to get analytics")
		dto.InternalServerError(ctx)
		return
	}

	resp.TotalSum = math.Round(resp.TotalSum*100) / 100
	resp.Average = math.Round(resp.Average*100) / 100
	resp.Median = math.Round(resp.Median*100) / 100
	resp.Percentile90 = math.Round(resp.Percentile90*100) / 100

	dto.SuccessResponse(ctx, resp)
}
