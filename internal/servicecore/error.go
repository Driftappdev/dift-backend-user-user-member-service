package servicecore

import "dift_user_insentive/user-member-service/internal/wrapper"

func NewServiceError(code string, status int, message string) *wrapper.BaseError {
	return wrapper.NewBaseError(code, status, message)
}
