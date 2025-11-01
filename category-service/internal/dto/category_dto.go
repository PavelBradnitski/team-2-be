package dto

type CreateCategoryInput struct {
	Name string `json:"name" binding:"required" example:"Новая категория"`
}

type ErrorResponse struct {
	Error string `json:"error" example:"Invalid ID"`
}

type CreateResponse struct {
	ID int64 `json:"id" example:"1"`
}
