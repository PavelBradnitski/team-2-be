package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"time"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/clients"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/dto"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/repository"
	"golang.org/x/sync/errgroup"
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
	repo              repository.DocumentRepository
	fileClient        clients.FileStorageClient
	interactionClient clients.InteractionClient
	userClient        clients.UserClient
}

// NewDocumentService создает новый экземпляр DocumentService.
func NewDocumentService(repo repository.DocumentRepository, fileClient clients.FileStorageClient, interactionClient clients.InteractionClient, userClient clients.UserClient) *DocumentService {
	return &DocumentService{
		repo:              repo,
		fileClient:        fileClient,
		interactionClient: interactionClient,
		userClient:        userClient,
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

// ListDocuments - финальная версия, которая агрегирует данные для списка документов.
func (s *DocumentService) ListDocuments(ctx context.Context, params ListDocumentsParams, userID int64, userRole string) ([]dto.DocumentListItemResponse, error) {
	// 1. Получаем базовый список документов из репозитория.
	// Он уже отфильтрован по роли, отсортирован и использует поиск.
	repoParams := repository.GetDocumentsParams{
		SearchTerm: params.SearchTerm,
		VisibleTo:  []string{userRole},
		SortBy:     params.SortBy,
		SortOrder:  params.SortOrder,
	}
	log.Printf("repoParams: %v\n", repoParams)
	docs, err := s.repo.GetWithFilters(ctx, repoParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get documents from repository: %w", err)
	}
	log.Printf("Got docs: %v\n", docs)
	// Если документов нет, сразу возвращаем пустой слайс.
	if len(docs) == 0 {
		return []dto.DocumentListItemResponse{}, nil
	}

	// 2. Собираем ID для bulk-запросов.
	docIDs := make([]int64, len(docs))
	// Используем map, чтобы получить только уникальные ID авторов.
	authorIDSet := make(map[int64]bool)
	for i, doc := range docs {
		docIDs[i] = doc.ID
		if !authorIDSet[doc.AuthorID] {
			authorIDSet[doc.AuthorID] = true
		}
	}
	authorIDs := make([]int64, 0, len(authorIDSet))
	for id := range authorIDSet {
		authorIDs = append(authorIDs, id)
	}

	// 3. Конкурентно запрашиваем данные у других сервисов.
	g, gCtx := errgroup.WithContext(ctx)
	var interactions map[int64]clients.InteractionData
	var authors map[int64]clients.UserInfo

	g.Go(func() error {
		var err error
		interactions, err = s.interactionClient.GetInteractionsForDocuments(gCtx, docIDs, userID)
		if err != nil {
			return fmt.Errorf("failed to get interactions data: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		var err error
		authors, err = s.userClient.GetUsersInfo(gCtx, authorIDs)
		if err != nil {
			return fmt.Errorf("failed to get user data: %w", err)
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}
	log.Printf("Got interations: %v\n", interactions)
	log.Printf("Got authors: %v\n", authors)
	// 4. Собираем финальный DTO-ответ.
	response := make([]dto.DocumentListItemResponse, len(docs))
	for i, doc := range docs {
		// Получаем данные по ID, с проверкой на случай отсутствия.
		interactionData := interactions[doc.ID] // Если нет, вернется пустая структура
		authorInfo := authors[doc.AuthorID]     // Если нет, вернется пустая структура

		authorName := "Unknown User"
		if authorInfo.Name != "" {
			authorName = authorInfo.Name
		}

		var visibleTo interface{}
		if len(doc.VisibleTo) == 0 {
			visibleTo = "all"
		} else {
			visibleTo = doc.VisibleTo
		}

		response[i] = dto.DocumentListItemResponse{
			ID:                  doc.ID,
			Title:               doc.Title,
			AuthorID:            doc.AuthorID,
			AuthorName:          authorName,
			CreatedAt:           doc.CreatedAt.Format(time.RFC3339),
			CategoryName:        doc.Category, // Пока используем строковое значение из БД
			VisibleTo:           visibleTo,
			Likes:               interactionData.Likes,
			Comments:            interactionData.CommentsCount,
			ViewedByCurrentUser: interactionData.IsViewedByCurrentUser,
		}
	}

	return response, nil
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

func (s *DocumentService) GetDocumentDetails(ctx context.Context, docID int64, userID int64) (*dto.DocumentResponse, error) {
	doc, err := s.repo.GetByID(ctx, docID)
	if err != nil {
		return nil, err
	}

	g, gCtx := errgroup.WithContext(ctx)

	var interactions map[int64]clients.InteractionData
	var authors map[int64]clients.UserInfo
	var fileInfo *clients.FileInfo

	// --- Запрос к interaction-service ---
	g.Go(func() error {
		var err error
		interactions, err = s.interactionClient.GetInteractionsForDocuments(gCtx, []int64{doc.ID}, userID)
		if err != nil {
			return fmt.Errorf("failed to get interactions data: %w", err)
		}
		return nil
	})

	// --- Запрос к user-service ---
	g.Go(func() error {
		var err error
		// Собираем все ID пользователей (пока только автор)
		// В будущем здесь могут быть ID авторов комментариев и т.д.
		userIDsToFetch := []int64{doc.AuthorID}
		authors, err = s.userClient.GetUsersInfo(gCtx, userIDsToFetch)
		if err != nil {
			return fmt.Errorf("failed to get user data: %w", err)
		}
		return nil
	})

	// --- Запрос к file-storage-service ---
	g.Go(func() error {
		var err error
		fileInfo, err = s.fileClient.GetFileInfo(gCtx, doc.FileID)
		if err != nil {
			return fmt.Errorf("failed to get file info: %w", err)
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}

	// 4. Все данные успешно собраны, собираем финальный DTO.
	return s.mapDocumentToResponse(doc, interactions[doc.ID], authors, fileInfo), nil
}

// Вспомогательная функция для маппинга
func (s *DocumentService) mapDocumentToResponse(doc *models.Document, interaction clients.InteractionData, authors map[int64]clients.UserInfo, fileInfo *clients.FileInfo) *dto.DocumentResponse {

	var visibleTo interface{}
	if len(doc.VisibleTo) == 0 {
		visibleTo = "all"
	} else {
		visibleTo = doc.VisibleTo
	}

	return &dto.DocumentResponse{
		ID:                  doc.ID,
		Title:               doc.Title,
		AuthorID:            doc.AuthorID,
		AuthorName:          authors[doc.AuthorID].Name,
		CreatedAt:           doc.CreatedAt.Format(time.RFC3339),
		CategoryID:          1, // Заглушка, нужна отдельная логика
		VisibleTo:           visibleTo,
		Likes:               interaction.Likes,
		LikedBy:             interaction.LikedBy,
		Comments:            interaction.CommentsCount,
		CommentsList:        []dto.DocumentComment{}, // TODO: Заполнять при запросе комментариев
		ViewedBy:            interaction.ViewedBy,
		ViewedByCurrentUser: interaction.IsViewedByCurrentUser,
		FileUrl:             fileInfo.FileURL,
		FileName:            fileInfo.FileName,
		FileSize:            fileInfo.FileSize,
	}
}
