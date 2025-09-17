package requests

type (
	InsertTodoDto struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description" binding:"required"`
	}

	TodoRequest struct {
	}
)
