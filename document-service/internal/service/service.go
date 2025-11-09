package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-1-auth-definitions/roles"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/clients"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/dto"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/repository"
	"golang.org/x/sync/errgroup"
)

var ErrTitleTooLong = errors.New("title cannot exceed 255 characters")
var ErrTitleInvalidChars = errors.New("title contains invalid characters")
var ErrForbidden = errors.New("access denied")
var ErrRoleInvalid = errors.New("invalid role provided")
var ErrCategoryNotFound = errors.New("category with the specified ID not found")

var titleRegex = regexp.MustCompile(`^[\p{L}\p{N}\s.,-?!()"]+$`)

type ListDocumentsResult struct {
	Documents  []dto.DocumentListItemResponse
	NextCursor int64
	HasMore    bool
}

// DocumentServicer определяет контракт для сервиса документов.
type DocumentServicer interface {
	CreateDocument(ctx context.Context, input dto.CreateDocumentInput, authorID int64, filename string, file io.Reader) (int64, error)
	GetDocumentDetails(ctx context.Context, docID int64, userID int64) (*dto.DocumentResponse, error)
	ListDocuments(ctx context.Context, params dto.ListDocumentsParams, userID int64, userRole string) (*ListDocumentsResult, error)
	UpdateDocument(ctx context.Context, id int64, userID int64, userRole string, input dto.UpdateDocumentInput) error
	PatchDocument(ctx context.Context, id int64, userID int64, userRole string, input dto.PatchDocumentInput) error
	DeleteDocument(ctx context.Context, id int64, userID int64, userRole string) error
}

var _ DocumentServicer = (*DocumentService)(nil)

// DocumentService определяет методы бизнес-логики для работы с документами.
type DocumentService struct {
	repo              repository.DocumentRepository
	fileClient        clients.FileStorageClient
	interactionClient clients.InteractionClient
	profileClient     clients.ProfileClient
	categoryClient    clients.CategoryClient
	logger            *slog.Logger
}

// NewDocumentService создает новый экземпляр DocumentService.
func NewDocumentService(
	repo repository.DocumentRepository,
	fileClient clients.FileStorageClient,
	interactionClient clients.InteractionClient,
	profileClient clients.ProfileClient,
	categoryClient clients.CategoryClient,
	logger *slog.Logger,
) *DocumentService {
	return &DocumentService{
		repo:              repo,
		fileClient:        fileClient,
		interactionClient: interactionClient,
		profileClient:     profileClient,
		categoryClient:    categoryClient,
		logger:            logger,
	}
}

func (s *DocumentService) loggerFromCtx(ctx context.Context) *slog.Logger {
	if logger, ok := ctx.Value("logger").(*slog.Logger); ok {
		return logger
	}
	return s.logger
}

// CreateDocument обрабатывает логику создания документа.
func (s *DocumentService) CreateDocument(ctx context.Context, input dto.CreateDocumentInput, authorID int64, filename string, file io.Reader) (int64, error) {

	logger := s.loggerFromCtx(ctx)
	logger.Info("creating new document")

	if len(input.Title) > 255 {
		logger.Warn("title validation failed: too long", slog.Int("length", len(input.Title)))
		return 0, ErrTitleTooLong
	}

	if !titleRegex.MatchString(input.Title) {
		logger.Warn("title validation failed: invalid characters", slog.String("title", input.Title))
		return 0, ErrTitleInvalidChars
	}

	categories, err := s.categoryClient.GetCategoriesInfo(ctx, []int64{input.CategoryID})
	if err != nil {
		return 0, fmt.Errorf("failed to verify category: %w", err)
	}
	if _, ok := categories[input.CategoryID]; !ok {
		return 0, ErrCategoryNotFound
	}

	if err := s.validateRoles(ctx, input.VisibleTo); err != nil {
		return 0, err
	}

	fileID, err := s.fileClient.UploadFile(ctx, filename, file)
	if err != nil {
		logger.Error("failed to upload file", slog.Any("error", err))
		return 0, fmt.Errorf("failed to upload file: %w", err)
	}
	logger.Debug("file uploaded successfully", slog.String("file_id", fileID))

	doc := &models.Document{
		Title:      input.Title,
		AuthorID:   authorID,
		CategoryID: input.CategoryID,
		VisibleTo:  input.VisibleTo,
		FileID:     fileID,
		CreatedAt:  time.Now(),
	}

	docID, err := s.repo.Create(ctx, doc)
	if err != nil {
		logger.Error("failed to create document record in db", slog.Any("error", err))
		return 0, err
	}

	logger.Info("document created successfully", slog.Int64("doc_id", docID))
	return docID, nil
}

// validateRoles проверяет, что все роли в слайсе существуют в системе.
func (s *DocumentService) validateRoles(ctx context.Context, rolesToCheck []string) error {
	logger := s.loggerFromCtx(ctx)
	for _, role := range rolesToCheck {
		if !roles.IsValid(role) {
			err := fmt.Errorf("%w: '%s'", ErrRoleInvalid, role)
			logger.Warn("role validation failed", slog.Any("error", err))
			return err
		}
	}
	return nil
}

// ListDocuments
func (s *DocumentService) ListDocuments(ctx context.Context, params dto.ListDocumentsParams, userID int64, userRole string) (*ListDocumentsResult, error) {
	logger := s.loggerFromCtx(ctx)
	logger.Info("listing documents")

	// Получаем базовый список документов из репозитория.
	repoParams := repository.GetDocumentsParams{
		SearchTerm: params.SearchTerm,
		CategoryID: params.CategoryID,
		VisibleTo:  []string{userRole},
		// SortBy:     params.SortBy,
		// SortOrder:  params.SortOrder,
		Limit:  params.Limit,
		Cursor: params.Cursor,
	}
	logger.Debug("fetching documents from repository", slog.Any("params", repoParams))
	docs, err := s.repo.GetWithFilters(ctx, repoParams)
	if err != nil {
		logger.Error("failed to get documents from repository", slog.Any("error", err))
		return nil, fmt.Errorf("failed to get documents from repository: %w", err)
	}
	hasMore := false
	if params.Limit > 0 && len(docs) > params.Limit {
		hasMore = true
		// Обрезаем лишний элемент, он нам был нужен только для проверки.
		docs = docs[:params.Limit]
	}
	if len(docs) == 0 {
		logger.Debug("no documents found for given criteria")
		return &ListDocumentsResult{
			Documents:  []dto.DocumentListItemResponse{},
			NextCursor: 0,
			HasMore:    false,
		}, nil
	}

	var nextCursor int64 = 0
	if hasMore {
		// Курсором для следующей страницы будет ID последнего элемента в текущем списке.
		nextCursor = docs[len(docs)-1].ID
	}

	categoryIDSet := make(map[int64]bool)
	for _, doc := range docs {
		if !categoryIDSet[doc.CategoryID] {
			categoryIDSet[doc.CategoryID] = true
		}
	}
	categoryIDs := make([]int64, 0, len(categoryIDSet))
	for id := range categoryIDSet {
		categoryIDs = append(categoryIDs, id)
	}

	// Собираем ID для bulk-запросов.
	docIDs, authorIDs := s.collectIDs(docs)
	logger.Debug("fetching additional data", slog.Any("doc_ids", docIDs), slog.Any("author_ids", authorIDs), slog.Any("categories_id", categoryIDs))
	// Конкурентно запрашиваем данные у других сервисов.
	g, gCtx := errgroup.WithContext(ctx)
	var interactions map[int64]clients.InteractionData
	var authors map[int64]clients.ProfileInfo
	var categories map[int64]clients.CategoryInfo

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
		authors, err = s.profileClient.GetProfilesInfo(gCtx, authorIDs)
		if err != nil {
			return fmt.Errorf("failed to get user data: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		var err error
		categories, err = s.categoryClient.GetCategoriesInfo(gCtx, categoryIDs)
		if err != nil {
			return fmt.Errorf("failed to get categories data: %w", err)
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}
	logger.Debug("successfully fetched additional data")
	responseItems := s.mapDocsToResponseList(docs, interactions, authors, categories)
	logger.Info("successfully listed documents", slog.Int("count", len(responseItems)))

	return &ListDocumentsResult{
		Documents:  responseItems,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

func (s *DocumentService) GetDocumentDetails(ctx context.Context, docID int64, userID int64) (*dto.DocumentResponse, error) {
	logger := s.loggerFromCtx(ctx)
	logger.Info("listing documents by id")

	doc, err := s.repo.GetByID(ctx, docID)
	if err != nil {
		logger.Error("failed to get document", slog.Any("error", err))
		return nil, err
	}

	g, gCtx := errgroup.WithContext(ctx)

	var interactions map[int64]clients.InteractionData
	var authors map[int64]clients.ProfileInfo
	var fileInfo *clients.FileInfo
	var categories map[int64]clients.CategoryInfo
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
		authors, err = s.profileClient.GetProfilesInfo(gCtx, userIDsToFetch)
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

	g.Go(func() error {
		var err error
		categories, err = s.categoryClient.GetCategoriesInfo(gCtx, []int64{doc.CategoryID})
		if err != nil {
			return fmt.Errorf("failed to get category data: %w", err)
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}
	logger.Debug("successfully fetched additional data")
	response := s.mapDocumentToResponse(doc, interactions[doc.ID], authors, fileInfo, categories)

	logger.Info("successfully find document")
	return response, nil
}

func (s *DocumentService) UpdateDocument(ctx context.Context, id int64, userID int64, userRole string, input dto.UpdateDocumentInput) error {
	logger := s.loggerFromCtx(ctx).With(slog.Int64("doc_id", id))
	logger.Info("updating document")

	existingDoc, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Error("failed to get document for update", slog.Any("error", err))
		return err
	}

	if err := s.validateRoles(ctx, input.VisibleTo); err != nil {
		return err
	}

	if existingDoc.AuthorID != userID && userRole != string(roles.Admin) {
		logger.Warn("update access denied", slog.Int64("owner_id", existingDoc.AuthorID))
		return ErrForbidden
	}
	existingDoc.Title = input.Title
	existingDoc.CategoryID = input.CategoryID
	existingDoc.VisibleTo = input.VisibleTo

	err = s.repo.Update(ctx, existingDoc)
	if err != nil {
		logger.Error("failed to update document in db", slog.Any("error", err))
		return err
	}

	logger.Info("document updated successfully")
	return nil
}

func (s *DocumentService) PatchDocument(ctx context.Context, id int64, userID int64, userRole string, input dto.PatchDocumentInput) error {
	logger := s.loggerFromCtx(ctx).With(slog.Int64("doc_id", id))
	logger.Info("patch document")

	if input.VisibleTo != nil {
		if err := s.validateRoles(ctx, *input.VisibleTo); err != nil {
			return err
		}
	}

	existingDoc, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Error("failed to get document for update", slog.Any("error", err))
		return err
	}
	if existingDoc.AuthorID != userID && userRole != string(roles.Admin) {
		logger.Warn("update access denied", slog.Int64("owner_id", existingDoc.AuthorID))
		return ErrForbidden
	}

	if input.Title != nil {
		existingDoc.Title = *input.Title
	}
	if input.CategoryID != nil {
		existingDoc.CategoryID = *input.CategoryID
	}
	if input.VisibleTo != nil {
		existingDoc.VisibleTo = *input.VisibleTo
	}

	err = s.repo.Update(ctx, existingDoc)
	if err != nil {
		logger.Error("failed to update document in db", slog.Any("error", err))
		return err
	}

	logger.Info("document updated successfully")
	return nil

}

func (s *DocumentService) DeleteDocument(ctx context.Context, id int64, userID int64, userRole string) error {
	logger := s.loggerFromCtx(ctx).With(slog.Int64("doc_id", id))
	logger.Info("deleting document")

	existingDoc, err := s.repo.GetByID(ctx, id)
	if err != nil {
		logger.Error("failed to get document for deletion", slog.Any("error", err))
		return err
	}

	if existingDoc.AuthorID != userID && userRole != "admin" {
		logger.Warn("delete access denied", slog.Int64("owner_id", existingDoc.AuthorID))
		return ErrForbidden
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		logger.Error("failed to delete document from db", slog.Any("error", err))
		return err
	}
	if err := s.fileClient.DeleteFile(ctx, existingDoc.FileID); err != nil {
		logger.Warn(
			"failed to delete file from storage, but document record was deleted",
			slog.String("file_id", existingDoc.FileID),
			slog.Any("error", err),
		)
	}

	logger.Info("document deleted successfully")

	return nil
}

// Вспомогательная функция для маппинга
func (s *DocumentService) mapDocumentToResponse(doc *models.Document, interaction clients.InteractionData, authors map[int64]clients.ProfileInfo, fileInfo *clients.FileInfo, categories map[int64]clients.CategoryInfo) *dto.DocumentResponse {

	var visibleTo interface{}
	if len(doc.VisibleTo) == 0 {
		visibleTo = "all"
	} else {
		visibleTo = doc.VisibleTo
	}

	categoryName := "Unknown Category"
	if cat, ok := categories[doc.CategoryID]; ok {
		categoryName = cat.Name
	}

	commentsList := make([]dto.DocumentComment, len(interaction.Comments))
	for i, comment := range interaction.Comments {
		// Собираем полное имя автора комментария
		commentAuthorName := strings.TrimSpace(fmt.Sprintf("%s %s", comment.Author.FirstName, comment.Author.LastName))
		if commentAuthorName == "" {
			commentAuthorName = "Anonymous"
		}
		var commentAuthorAvatarURL string
		if comment.Author.AvatarURL != "" {
			commentAuthorAvatarURL = comment.Author.AvatarURL
		}
		commentsList[i] = dto.DocumentComment{
			ID:              comment.ID,
			AuthorID:        comment.Author.ID,
			AuthorName:      commentAuthorName,
			AuthorAvatarURL: commentAuthorAvatarURL,
			Text:            comment.Text,
			CreatedAt:       comment.CreatedAt.Format(time.RFC3339),
		}
	}
	// --- Логика для автора документа ---
	authorInfo := authors[doc.AuthorID]
	authorName := strings.TrimSpace(fmt.Sprintf("%s %s", authorInfo.FirstName, authorInfo.LastName))
	if authorName == "" {
		authorName = "Unknown User"
	}
	var authorAvatarURL string
	if authorInfo.AvatarURL != nil {
		authorAvatarURL = *authorInfo.AvatarURL
	}
	return &dto.DocumentResponse{
		ID:                  doc.ID,
		Title:               doc.Title,
		AuthorID:            doc.AuthorID,
		AuthorName:          authorName,
		AuthorAvatarURL:     authorAvatarURL,
		CreatedAt:           doc.CreatedAt.Format(time.RFC3339),
		CategoryID:          doc.CategoryID,
		CategoryName:        categoryName,
		VisibleTo:           visibleTo,
		Likes:               interaction.Likes,
		LikedBy:             interaction.LikedBy,
		Comments:            len(interaction.Comments),
		CommentsList:        commentsList,
		ViewedBy:            interaction.ViewedBy,
		ViewedByCurrentUser: interaction.IsViewedByCurrentUser,
		FileUrl:             fileInfo.FileURL,
		FileName:            fileInfo.FileName,
		FileSize:            fileInfo.FileSize,
	}
}

func (s *DocumentService) collectIDs(docs []models.Document) (docIDs, authorIDs []int64) {
	docIDs = make([]int64, len(docs))
	authorIDSet := make(map[int64]bool)
	for i, doc := range docs {
		docIDs[i] = doc.ID
		if !authorIDSet[doc.AuthorID] {
			authorIDSet[doc.AuthorID] = true
		}
	}
	authorIDs = make([]int64, 0, len(authorIDSet))
	for id := range authorIDSet {
		authorIDs = append(authorIDs, id)
	}
	return
}

func (s *DocumentService) mapDocsToResponseList(docs []models.Document, interactions map[int64]clients.InteractionData, profiles map[int64]clients.ProfileInfo, categories map[int64]clients.CategoryInfo) []dto.DocumentListItemResponse {
	response := make([]dto.DocumentListItemResponse, len(docs))
	for i, doc := range docs {

		interactionData := interactions[doc.ID]
		authorInfo := profiles[doc.AuthorID]
		authorName := strings.TrimSpace(fmt.Sprintf("%s %s", authorInfo.FirstName, authorInfo.LastName))
		if authorName == "" {
			authorName = "Unknown User"
		}
		var authorAvatarURL string
		// Безопасно извлекаем URL, если он не null
		if authorInfo.AvatarURL != nil {
			authorAvatarURL = *authorInfo.AvatarURL
		}
		categoryInfo := categories[doc.CategoryID]
		categoryName := "Unknown Category"
		if categoryInfo.Name != "" {
			categoryName = categoryInfo.Name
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
			AuthorAvatarURL:     authorAvatarURL,
			CreatedAt:           doc.CreatedAt.Format(time.RFC3339),
			CategoryID:          doc.CategoryID,
			CategoryName:        categoryName,
			VisibleTo:           visibleTo,
			Likes:               interactionData.Likes,
			Comments:            len(interactionData.Comments),
			ViewedByCurrentUser: interactionData.IsViewedByCurrentUser,
		}
	}
	return response
}
