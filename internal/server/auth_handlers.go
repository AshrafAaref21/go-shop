package server

import (
	"github.com/AshrafAaref21/go-shop/internal/dto"
	"github.com/AshrafAaref21/go-shop/internal/utils"
	"github.com/gin-gonic/gin"
)

// @Summary Register a new user
// @Description Create a new user account with email and password
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "User registration data"
// @Success 201 {object} utils.Response{data=dto.AuthResponse} "User registered successfully"
// @Failure 400 {object} utils.Response "Invalid request data or user already exists"
// @Router /auth/register [post]
func (s *Server) register(ctx *gin.Context) {
	var req dto.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(ctx, "Invalid Request Data.", err)
		return
	}
	authService := s.authService
	respose, err := authService.Register(&req)
	if err != nil {
		utils.BadRequestResponse(ctx, "Registration Failed.", err)
		return
	}
	utils.CreatedResponse(ctx, "User Registered Successfully.", respose)
}

// @Summary User login
// @Description Authenticate user with email and password
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "User login credentials"
// @Success 200 {object} utils.Response{data=dto.AuthResponse} "Login successful"
// @Failure 401 {object} utils.Response "Invalid credentials"
// @Router /auth/login [post]
func (s *Server) login(ctx *gin.Context) {
	var req dto.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(ctx, "Invalid Request Data.", err)
		return
	}
	authService := s.authService
	respose, err := authService.Login(&req)
	if err != nil {
		utils.UnauthorizedResponse(ctx, "Login Failed.")
		return
	}
	utils.SuccessResponse(ctx, "User Login Successfully.", respose)
}

// @Summary Refresh access token
// @Description Get a new access token using refresh token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.RefreshTokenRequest true "Refresh token"
// @Success 200 {object} utils.Response{data=dto.AuthResponse} "Token refreshed successfully"
// @Failure 401 {object} utils.Response "Invalid refresh token"
// @Router /auth/refresh [post]
func (s *Server) refreshToken(ctx *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(ctx, "Invalid Request Data.", err)
		return
	}
	authService := s.authService
	respose, err := authService.RefreshToken(&req)
	if err != nil {
		utils.UnauthorizedResponse(ctx, "Refresh Token Failed.")
		return
	}
	utils.SuccessResponse(ctx, "User Refresh Token Successfully.", respose)
}

// @Summary User logout
// @Description Invalidate refresh token and logout user
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.RefreshTokenRequest true "Refresh token to invalidate"
// @Success 200 {object} utils.Response "Logout successful"
// @Failure 400 {object} utils.Response "Invalid request data"
// @Router /auth/logout [post]
func (s *Server) logout(ctx *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(ctx, "Invalid Request Data.", err)
		return
	}
	authService := s.authService
	err := authService.Logout(req.RefreshToken)
	if err != nil {
		utils.InternalServerErrorResponse(ctx, "Logout Failed.", err)
		return
	}
	utils.SuccessResponse(ctx, "User Logout Successfully.", nil)
}
