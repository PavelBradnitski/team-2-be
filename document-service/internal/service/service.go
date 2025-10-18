package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
	"time"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/clients"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/dto"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/repository"
)

var ErrForbidden = errors.New("access denied")

type ListDocumentsParams struct {
	SearchTerm *string
	// VisibleTo  []string
	SortBy    string
	SortOrder string
}

// DocumentService определяет методы бизнес-логики для работы с документами.
type DocumentService struct {
	repo       repository.DocumentRepository
	fileClient clients.FileStorageClient
}

// NewDocumentService создает новый экземпляр DocumentService.
func NewDocumentService(repo repository.DocumentRepository, fileClient clients.FileStorageClient) *DocumentService {
	return &DocumentService{
		repo:       repo,
		fileClient: fileClient,
	}
}

// CreateDocument обрабатывает логику создания документа.
func (s *DocumentService) CreateDocument(ctx context.Context, input dto.CreateDocumentInput, authorID int64, filename string, file io.Reader) (int64, error) {
	// TODO: Здесь должна быть логика валидации полей согласно требованиям,
	// например, проверка длины названия, допустимых символов и т.д.

	fileID, err := s.fileClient.UploadFile(ctx, filename, file)
	if err != nil {
		return 0, fmt.Errorf("failed to upload file: %w", err)
	}

	doc := &models.Document{
		Title:     input.Title,
		AuthorID:  authorID,
		Category:  input.Category,
		VisibleTo: input.VisibleTo,
		FileID:    fileID,
		CreatedAt: time.Now(),
	}

	return s.repo.Create(ctx, doc)
}

// ListDocuments - обновленная версия с логикой валидации
func (s *DocumentService) ListDocuments(ctx context.Context, params ListDocumentsParams, userRole string) ([]models.Document, error) {
	allowedSortBy := map[string]bool{
		"title":      true,
		"created_at": true,
		"category":   true,
	}
	if params.SortBy != "" && !allowedSortBy[params.SortBy] {
		params.SortBy = ""
	}

	if strings.ToUpper(params.SortOrder) != "ASC" && strings.ToUpper(params.SortOrder) != "DESC" {
		params.SortOrder = "DESC"
	}

	repoParams := repository.GetDocumentsParams{
		SearchTerm: params.SearchTerm,
		VisibleTo:  []string{userRole},
		SortBy:     params.SortBy,
		SortOrder:  params.SortOrder,
	}

	return s.repo.GetWithFilters(ctx, repoParams)
}

func (s *DocumentService) UpdateDocument(ctx context.Context, id int64, userID int64, userRole string, input dto.UpdateDocumentInput) error {
	existingDoc, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// TODO: Заменить "admin" на значения из UserRole
	if existingDoc.AuthorID != userID && userRole != "admin" {
		return ErrForbidden
	}
	existingDoc.Title = input.Title
	existingDoc.Category = input.Category
	existingDoc.VisibleTo = input.VisibleTo

	return s.repo.Update(ctx, existingDoc)
}

func (s *DocumentService) PatchDocument(ctx context.Context, id int64, userID int64, userRole string, input dto.PatchDocumentInput) error {
	existingDoc, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if existingDoc.AuthorID != userID && userRole != "admin" {
		return ErrForbidden
	}

	if input.Title != nil {
		existingDoc.Title = *input.Title
	}
	if input.Category != nil {
		existingDoc.Category = *input.Category
	}
	if input.VisibleTo != nil {
		existingDoc.VisibleTo = *input.VisibleTo
	}

	return s.repo.Update(ctx, existingDoc)
}

func (s *DocumentService) DeleteDocument(ctx context.Context, id int64, userID int64, userRole string) error {
	existingDoc, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if existingDoc.AuthorID != userID && userRole != "admin" {
		return ErrForbidden
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	if err := s.fileClient.DeleteFile(ctx, existingDoc.FileID); err != nil {
		log.Printf("WARN: failed to delete file %s from storage, but document record was deleted: %v", existingDoc.FileID, err)
	}

	return nil
}
