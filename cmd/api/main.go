package main

import (
	booksController "libmvc/internal/books/controllers"
	bookRepository "libmvc/internal/books/repositories"
	bookService "libmvc/internal/books/services"
	loanController "libmvc/internal/loans/controllers"
	loanRepository "libmvc/internal/loans/repositories"
	loanService "libmvc/internal/loans/services"
	userController "libmvc/internal/users/controllers"
	userRepository "libmvc/internal/users/repositories"
	userService "libmvc/internal/users/services"
	"libmvc/web"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {

	router := gin.Default()

	userRepository := userRepository.NewUserRepository()
	userService := userService.NewUserService(userRepository)

	usersCtrlr := userController.NewUserController(userService)
	usersCtrlr.RegisterRoutes(router)

	bookRepository := bookRepository.NewBookRepository()
	bookService := bookService.NewBookService(bookRepository)

	booksCtrlr := booksController.NewBookController(bookService)
	booksCtrlr.RegisterRoutes(router)

	loanRepository := loanRepository.NewLoanRepository()
	loanService := loanService.NewLoansService(loanRepository, userService, bookService)
	loanCtrl := loanController.NewLoanController(loanService)

	webCtrl := web.NewWebController(bookService, loanService, userService)
	webCtrl.RegisterRoutes(router)

	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE"}
	router.Use(cors.New(config))

	loanCtrl.RegisterRoutes(router)

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}

}
