package request

type RoleCreateRequest struct {
	Name string `json:"name" validate:"required"`
}

type RoleUpdateRequest struct {
	Name string `json:"name" validate:"required"`
}
