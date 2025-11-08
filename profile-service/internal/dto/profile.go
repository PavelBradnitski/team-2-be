package dto

type CreateProfileRequest struct {
	FirstName string `json:"firstName" binding:"required"`
	LastName  string `json:"lastName" binding:"required"`
}

type UpdateProfileRequest struct {
	FirstName string `json:"firstName" binding:"required"`
	LastName  string `json:"lastName" binding:"required"`
}

type ProfileResponse struct {
	FirstName string  `json:"firstName"`
	LastName  string  `json:"lastName"`
	AvatarURL *string `json:"avatar_url"`
}

type BatchGetProfilesRequest struct {
	UserIDs []string `json:"userIds" binding:"required"`
}

type BatchGetProfilesResponse struct {
	Profiles map[string]ProfileResponse `json:"profiles"`
}

type CreateProfileResponse struct {
	ID int64 `json:"id"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type SearchProfilesResponse struct {
	ProfileIDs []int64 `json:"profile_ids"`
}
