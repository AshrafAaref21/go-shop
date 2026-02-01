package server

import (
	"github.com/AshrafAaref21/go-shop/internal/dto"
	"github.com/AshrafAaref21/go-shop/internal/utils"
	"github.com/gin-gonic/gin"
)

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
