package controllers

import (
	"libmvc/internal/loans/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type LoanController struct {
	loanService models.LoanService
}

func NewLoanController(service models.LoanService) *LoanController {
	return &LoanController{
		loanService: service,
	}
}

func (l *LoanController) RegisterRoutes(r *gin.Engine) {
	loans := r.Group("/loan")
	{
		loans.POST("", l.CreateLoan)
		loans.GET("/:id", l.GetLoan)
		loans.GET("", l.GetAllLoans)
		loans.PUT("/:id/return", l.ReturnLoan)

	}

	users := r.Group("/loans/user")
	{
		users.GET("/:id", l.GetUserLoans)
	}
}

func (l *LoanController) CreateLoan(ctx *gin.Context) {
	var request struct {
		BookId int64 `json:"book_id"`
		UserId int64 `json:"user_id"`
	}

	if err := ctx.ShouldBind(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	loan, err := l.loanService.Create(request.BookId, request.UserId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": loan})
}

func (l *LoanController) GetLoan(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid loan id"})
		return
	}

	loan, err := l.loanService.GetLoan(id)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, loan)
}

func (l *LoanController) GetAllLoans(ctx *gin.Context) {
	loans, err := l.loanService.GetAllLoans()

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, loans)

}

func (l *LoanController) GetUserLoans(ctx *gin.Context) {
	userId, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user id"})
		return
	}

	loans, err := l.loanService.GetLoansByUserId(userId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, loans)
}

func (l *LoanController) ReturnLoan(ctx *gin.Context) {
	userId, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid loan id"})
		return
	}

	err = l.loanService.ReturnLoan(userId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.Status(http.StatusOK)
}
