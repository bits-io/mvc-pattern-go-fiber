package controllers

import (
	"mvc-pattern-go/models"
	"mvc-pattern-go/services"
	"mvc-pattern-go/utils"

	"github.com/gofiber/fiber/v2"
)

type AuthController struct {
	authService services.AuthService
}

func NewAuthController(authService services.AuthService) *AuthController {
	return &AuthController{authService}
}

// POST /api/auth/register
func (ctrl *AuthController) Register(c *fiber.Ctx) error {
	req := new(models.RegisterRequest)

	if err := c.BodyParser(req); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	// Basic validation
	if req.Name == "" || req.Email == "" || req.Password == "" {
		return utils.Error(c, fiber.StatusBadRequest, "Name, email, and password are required")
	}
	if len(req.Password) < 6 {
		return utils.Error(c, fiber.StatusBadRequest, "Password must be at least 6 characters")
	}

	result, err := ctrl.authService.Register(req)
	if err != nil {
		return utils.Error(c, fiber.StatusConflict, err.Error())
	}

	return utils.Success(c, fiber.StatusCreated, "Registration successful", result)
}

// POST /api/auth/login
func (ctrl *AuthController) Login(c *fiber.Ctx) error {
	req := new(models.LoginRequest)

	if err := c.BodyParser(req); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if req.Email == "" || req.Password == "" {
		return utils.Error(c, fiber.StatusBadRequest, "Email and password are required")
	}

	result, err := ctrl.authService.Login(req)
	if err != nil {
		return utils.Error(c, fiber.StatusUnauthorized, err.Error())
	}

	return utils.Success(c, fiber.StatusOK, "Login successful", result)
}

// GET /api/auth/me  [Protected]
func (ctrl *AuthController) Me(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok {
		return utils.Error(c, fiber.StatusUnauthorized, "Unauthorized")
	}

	result, err := ctrl.authService.Me(userID)
	if err != nil {
		return utils.Error(c, fiber.StatusNotFound, err.Error())
	}

	return utils.Success(c, fiber.StatusOK, "User profile fetched", result)
}

// POST /api/auth/refresh
func (ctrl *AuthController) Refresh(c *fiber.Ctx) error {
	req := new(models.RefreshRequest)

	if err := c.BodyParser(req); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if req.RefreshToken == "" {
		return utils.Error(c, fiber.StatusBadRequest, "Refresh token is required")
	}

	result, err := ctrl.authService.RefreshToken(req.RefreshToken)
	if err != nil {
		return utils.Error(c, fiber.StatusUnauthorized, err.Error())
	}

	return utils.Success(c, fiber.StatusOK, "Token refreshed successfully", result)
}
