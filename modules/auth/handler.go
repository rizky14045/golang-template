package auth

import (
	"errors"
	"net/http"
	"template/helper"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	service AuthService
}

func NewAuthHandler(service AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) Login(context *gin.Context) {

	var request AuthRequest
	err := context.ShouldBindJSON(&request)
	if err != nil {
		var validationErrors validator.ValidationErrors
		if errors.As(err, &validationErrors) {
			errorsMap := make(map[string][]string)
			for _, fieldErr := range validationErrors {
				fieldName := fieldErr.Field()
				message := helper.ValidationMessage(fieldErr)
				errorsMap[fieldName] = append(errorsMap[fieldName], message)
			}

			helper.LogError("Validation error", err)
			helper.JsonResponse(
				context,
				false,
				"The given data was invalid.",
				nil,
				gin.H{"errors": errorsMap},
				http.StatusBadRequest,
			)
			return
		}

		helper.LogError("Bind error", err)
		helper.JsonResponse(
			context,
			false,
			"Request failed",
			nil,
			nil,
			http.StatusBadRequest,
		)
		return
	}

	user, err := h.service.FindByEmail(request.Email)
	if err != nil {
		helper.LogError("User not found", err)
		helper.JsonResponse(
			context,
			false,
			"User not found",
			nil,
			nil,
			http.StatusNotFound)
		return
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password))
	if err != nil {
		helper.LogError("Password mismatch", err)
		helper.JsonResponse(
			context,
			false,
			"Password is incorrect",
			nil,
			nil,
			http.StatusUnauthorized)
		return
	}
	token, err := h.service.JwtToken(user)
	if err != nil {
		helper.LogError("Failed to generate JWT token", err)
		helper.JsonResponse(
			context,
			false,
			"Failed to generate JWT token",
			nil,
			nil,
			http.StatusInternalServerError)
		return
	}
	helper.LogRequest(context, http.StatusOK)
	helper.JsonResponse(
		context,
		true,
		"Login successful",
		map[string]string{"token": token},
		nil,
		http.StatusOK,
	)

}

func (h *AuthHandler) Logout(context *gin.Context) {

	helper.JsonResponse(
		context,
		true,
		"Logout successful",
		nil,
		nil,
		http.StatusOK,
	)
}
