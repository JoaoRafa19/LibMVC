package web

import (
	"html/template"
	"path/filepath"
	"strconv"
	"strings"

	bookModels "libmvc/internal/books/models"
	loanModels "libmvc/internal/loans/models"
	userModels "libmvc/internal/users/models"

	"github.com/gin-gonic/gin"
)

type WebController struct {
	templates   *template.Template
	bookService bookModels.BookService
	loanService loanModels.LoanService
	userService userModels.UserService
}

func NewWebController(
	bookService bookModels.BookService,
	loanService loanModels.LoanService,
	userService userModels.UserService,
) *WebController {
	return &WebController{
		templates:   template.Must(parseTemplates()),
		bookService: bookService,
		loanService: loanService,
		userService: userService,
	}
}

func parseTemplates() (*template.Template, error) {
	patterns := []string{
		"templates/*.html",
		filepath.Join("libmvc", "templates", "*.html"),
	}

	var lastErr error
	for _, pattern := range patterns {
		templ, err := template.ParseGlob(pattern)
		if err == nil {
			return templ, nil
		}
		lastErr = err
	}

	return nil, lastErr
}

func (w *WebController) RegisterRoutes(router *gin.Engine) {
	router.GET("/", w.Home)

	app := router.Group("/app")
	{
		app.GET("", w.Home)
		app.GET("/books", w.BooksPage)
		app.POST("/books", w.CreateBook)
		app.GET("/books/:id/edit", w.EditBookPage)
		app.POST("/books/:id/edit", w.UpdateBook)
		app.POST("/books/:id/delete", w.DeleteBook)

		app.GET("/users", w.UsersPage)
		app.POST("/users", w.CreateUser)
		app.GET("/users/:id/edit", w.EditUserPage)
		app.POST("/users/:id/edit", w.UpdateUser)
		app.POST("/users/:id/delete", w.DeleteUser)
		app.GET("/users/:id/loans", w.UserLoansPage)

		app.GET("/loans", w.LoansPage)
		app.POST("/loans", w.CreateLoan)
		app.POST("/loans/:id/return", w.ReturnLoan)
	}
}

func (w *WebController) Home(ctx *gin.Context) {
	data, err := w.baseData("dashboard")
	if err != nil {
		ctx.String(500, "Error loading dashboard: %v", err)
		return
	}

	w.render(ctx, data)
}

func (w *WebController) BooksPage(ctx *gin.Context) {
	data, err := w.baseData("books")
	if err != nil {
		ctx.String(500, "Error loading books: %v", err)
		return
	}

	query := strings.TrimSpace(ctx.Query("q"))
	if query != "" {
		data["SearchQuery"] = query
		data["Books"] = filterBooks(data["Books"].([]*bookModels.Book), query)
	}

	w.render(ctx, data)
}

func (w *WebController) EditBookPage(ctx *gin.Context) {
	data, err := w.baseData("books")
	if err != nil {
		ctx.String(500, "Error loading books: %v", err)
		return
	}

	bookID, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.String(400, "Invalid book id")
		return
	}

	book, err := w.bookService.GetBook(bookID)
	if err != nil {
		ctx.String(404, "Book not found")
		return
	}

	data["IsEdit"] = true
	data["Book"] = book
	w.render(ctx, data)
}

func (w *WebController) UsersPage(ctx *gin.Context) {
	data, err := w.baseData("users")
	if err != nil {
		ctx.String(500, "Error loading users: %v", err)
		return
	}

	query := strings.TrimSpace(ctx.Query("q"))
	if query != "" {
		data["SearchQuery"] = query
		data["Users"] = filterUsers(data["Users"].([]*userModels.User), query)
	}

	w.render(ctx, data)
}

func (w *WebController) EditUserPage(ctx *gin.Context) {
	data, err := w.baseData("users")
	if err != nil {
		ctx.String(500, "Error loading users: %v", err)
		return
	}

	userID, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.String(400, "Invalid user id")
		return
	}

	user, err := w.userService.GetUser(userID)
	if err != nil {
		ctx.String(404, "User not found")
		return
	}

	data["IsEdit"] = true
	data["User"] = user
	w.render(ctx, data)
}

func (w *WebController) UserLoansPage(ctx *gin.Context) {
	data, err := w.baseData("users")
	if err != nil {
		ctx.String(500, "Error loading users: %v", err)
		return
	}

	userID, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.String(400, "Invalid user id")
		return
	}

	user, err := w.userService.GetUser(userID)
	if err != nil {
		ctx.String(404, "User not found")
		return
	}

	loans, err := w.loanService.GetLoansByUserId(userID)
	if err != nil {
		ctx.String(500, "Error loading loans: %v", err)
		return
	}

	data["ShowUserLoans"] = true
	data["User"] = user
	data["Loans"] = loans
	w.render(ctx, data)
}

func (w *WebController) LoansPage(ctx *gin.Context) {
	data, err := w.baseData("loans")
	if err != nil {
		ctx.String(500, "Error loading loans: %v", err)
		return
	}

	query := strings.TrimSpace(ctx.Query("q"))
	statusFilter := strings.ToUpper(strings.TrimSpace(ctx.Query("status")))

	filtered := data["Loans"].([]*loanModels.Loan)
	if query != "" || statusFilter != "" {
		filtered = filterLoans(filtered, query, statusFilter)
	}

	data["SearchQuery"] = query
	data["StatusFilter"] = strings.ToLower(statusFilter)
	data["Loans"] = filtered
	w.render(ctx, data)
}

func (w *WebController) CreateBook(ctx *gin.Context) {
	var form struct {
		Title    string `form:"title" binding:"required"`
		Author   string `form:"author" binding:"required"`
		Quantity int    `form:"quantity" binding:"required"`
	}

	if err := ctx.ShouldBind(&form); err != nil {
		w.AddflashMessage(ctx, "Dados invalidos para o livro.", "error")
		ctx.Redirect(302, "/app/books")
		return
	}

	err := w.bookService.Create(&bookModels.Book{
		Title:    form.Title,
		Author:   form.Author,
		Quantity: form.Quantity,
	})
	if err != nil {
		w.AddflashMessage(ctx, err.Error(), "error")
		ctx.Redirect(302, "/app/books")
		return
	}

	w.AddflashMessage(ctx, "Livro criado com sucesso.", "success")
	ctx.Redirect(302, "/app/books")
}

func (w *WebController) UpdateBook(ctx *gin.Context) {
	bookID, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.String(400, "Invalid book id")
		return
	}

	currentBook, err := w.bookService.GetBook(bookID)
	if err != nil {
		w.AddflashMessage(ctx, "Livro nao encontrado.", "error")
		ctx.Redirect(302, "/app/books")
		return
	}

	var form struct {
		Title    string `form:"title" binding:"required"`
		Author   string `form:"author" binding:"required"`
		Quantity int    `form:"quantity" binding:"required"`
	}

	if err := ctx.ShouldBind(&form); err != nil {
		w.AddflashMessage(ctx, "Dados invalidos para o livro.", "error")
		ctx.Redirect(302, "/app/books/"+ctx.Param("id")+"/edit")
		return
	}

	book := &bookModels.Book{
		ID:        currentBook.ID,
		Title:     form.Title,
		Author:    form.Author,
		Quantity:  form.Quantity,
		CreatedAt: currentBook.CreatedAt,
		UpdatedAt: currentBook.UpdatedAt,
	}

	if err := w.bookService.UpdateBook(bookID, book); err != nil {
		w.AddflashMessage(ctx, err.Error(), "error")
		ctx.Redirect(302, "/app/books/"+ctx.Param("id")+"/edit")
		return
	}

	w.AddflashMessage(ctx, "Livro atualizado com sucesso.", "success")
	ctx.Redirect(302, "/app/books")
}

func (w *WebController) DeleteBook(ctx *gin.Context) {
	bookID, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.String(400, "Invalid book id")
		return
	}

	if err := w.bookService.DeleteBook(bookID); err != nil {
		w.AddflashMessage(ctx, err.Error(), "error")
		ctx.Redirect(302, "/app/books")
		return
	}

	w.AddflashMessage(ctx, "Livro removido com sucesso.", "success")
	ctx.Redirect(302, "/app/books")
}

func (w *WebController) CreateUser(ctx *gin.Context) {
	var form struct {
		Name  string `form:"name" binding:"required"`
		Email string `form:"email" binding:"required,email"`
	}

	if err := ctx.ShouldBind(&form); err != nil {
		w.AddflashMessage(ctx, "Dados invalidos para o usuario.", "error")
		ctx.Redirect(302, "/app/users")
		return
	}

	user := &userModels.User{
		Name:  form.Name,
		Email: form.Email,
	}

	if err := w.userService.CreateUser(user); err != nil {
		w.AddflashMessage(ctx, err.Error(), "error")
		ctx.Redirect(302, "/app/users")
		return
	}

	w.AddflashMessage(ctx, "Usuario criado com sucesso.", "success")
	ctx.Redirect(302, "/app/users")
}

func (w *WebController) UpdateUser(ctx *gin.Context) {
	userID, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.String(400, "Invalid user id")
		return
	}

	currentUser, err := w.userService.GetUser(userID)
	if err != nil {
		w.AddflashMessage(ctx, "Usuario nao encontrado.", "error")
		ctx.Redirect(302, "/app/users")
		return
	}

	var form struct {
		Name  string `form:"name" binding:"required"`
		Email string `form:"email" binding:"required,email"`
	}

	if err := ctx.ShouldBind(&form); err != nil {
		w.AddflashMessage(ctx, "Dados invalidos para o usuario.", "error")
		ctx.Redirect(302, "/app/users/"+ctx.Param("id")+"/edit")
		return
	}

	user := &userModels.User{
		ID:        currentUser.ID,
		Name:      form.Name,
		Email:     form.Email,
		CreatedAt: currentUser.CreatedAt,
		UpdateAt:  currentUser.UpdateAt,
	}

	if _, err := w.userService.UpdateUser(userID, user); err != nil {
		w.AddflashMessage(ctx, err.Error(), "error")
		ctx.Redirect(302, "/app/users/"+ctx.Param("id")+"/edit")
		return
	}

	w.AddflashMessage(ctx, "Usuario atualizado com sucesso.", "success")
	ctx.Redirect(302, "/app/users")
}

func (w *WebController) DeleteUser(ctx *gin.Context) {
	userID, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.String(400, "Invalid user id")
		return
	}

	if err := w.userService.DeleteUser(userID); err != nil {
		w.AddflashMessage(ctx, err.Error(), "error")
		ctx.Redirect(302, "/app/users")
		return
	}

	w.AddflashMessage(ctx, "Usuario removido com sucesso.", "success")
	ctx.Redirect(302, "/app/users")
}

func (w *WebController) CreateLoan(ctx *gin.Context) {
	var form struct {
		BookID int64 `form:"book_id" binding:"required"`
		UserID int64 `form:"user_id" binding:"required"`
	}

	if err := ctx.ShouldBind(&form); err != nil {
		w.AddflashMessage(ctx, "Dados invalidos para o emprestimo.", "error")
		ctx.Redirect(302, "/app/loans")
		return
	}

	if _, err := w.loanService.Create(form.BookID, form.UserID); err != nil {
		w.AddflashMessage(ctx, err.Error(), "error")
		ctx.Redirect(302, "/app/loans")
		return
	}

	w.AddflashMessage(ctx, "Emprestimo criado com sucesso.", "success")
	ctx.Redirect(302, "/app/loans")
}

func (w *WebController) ReturnLoan(ctx *gin.Context) {
	loanID, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.String(400, "Invalid loan id")
		return
	}

	if err := w.loanService.ReturnLoan(loanID); err != nil {
		w.AddflashMessage(ctx, err.Error(), "error")
		ctx.Redirect(302, "/app/loans")
		return
	}

	w.AddflashMessage(ctx, "Emprestimo devolvido com sucesso.", "success")
	ctx.Redirect(302, "/app/loans")
}

func (w *WebController) baseData(activeSection string) (gin.H, error) {
	books, err := w.bookService.GetAllBooks()
	if err != nil {
		return nil, err
	}

	users, err := w.userService.GetAllUsers()
	if err != nil {
		return nil, err
	}

	loans, err := w.loanService.GetAllLoans()
	if err != nil {
		return nil, err
	}

	booksMap := make(map[int64]*bookModels.Book, len(books))
	for _, book := range books {
		booksMap[book.ID] = book
	}

	usersMap := make(map[int64]*userModels.User, len(users))
	for _, user := range users {
		usersMap[user.ID] = user
	}

	activeLoans := 0
	for _, loan := range loans {
		if loan.Status == loanModels.ACTIVE {
			activeLoans++
		}
	}

	availableBooks := 0
	for _, book := range books {
		if book.Quantity > 0 {
			availableBooks++
		}
	}

	flashMessage, flashType := w.GetflashMessage(ctxOrNil{})

	return gin.H{
		"Title":         "Library Management System",
		"Books":         books,
		"Users":         users,
		"Loans":         loans,
		"BooksMap":      booksMap,
		"UsersMap":      usersMap,
		"ActiveSection": activeSection,
		"FlashMessage":  flashMessage,
		"FlashType":     flashType,
		"Stats": gin.H{
			"TotalBooks":     len(books),
			"TotalUsers":     len(users),
			"TotalLoans":     len(loans),
			"ActiveLoans":    activeLoans,
			"AvailableBooks": availableBooks,
		},
	}, nil
}

func (w *WebController) render(ctx *gin.Context, data gin.H) {
	flashMessage, flashType := w.GetflashMessage(ctx)
	data["FlashMessage"] = flashMessage
	data["FlashType"] = flashType

	if err := w.templates.ExecuteTemplate(ctx.Writer, "layout", data); err != nil {
		ctx.String(500, "Error rendering template: %v", err)
	}
}

func (w *WebController) AddflashMessage(ctx *gin.Context, message, messageType string) {
	ctx.SetCookie("flash_message", message, 1, "/", "", false, true)
	ctx.SetCookie("flash_message_type", messageType, 1, "/", "", false, true)
}

func (w *WebController) GetflashMessage(ctx cookieContext) (string, string) {
	message, _ := ctx.Cookie("flash_message")
	messageType, _ := ctx.Cookie("flash_message_type")
	ctx.SetCookie("flash_message", "", 1, "/", "", false, true)
	ctx.SetCookie("flash_message_type", "", 1, "/", "", false, true)
	return message, messageType
}

type cookieContext interface {
	Cookie(string) (string, error)
	SetCookie(string, string, int, string, string, bool, bool)
}

type ctxOrNil struct{}

func (ctxOrNil) Cookie(string) (string, error) { return "", nil }
func (ctxOrNil) SetCookie(string, string, int, string, string, bool, bool) {
}

func filterBooks(books []*bookModels.Book, query string) []*bookModels.Book {
	query = strings.ToLower(query)
	filtered := make([]*bookModels.Book, 0, len(books))
	for _, book := range books {
		if strings.Contains(strings.ToLower(book.Title), query) ||
			strings.Contains(strings.ToLower(book.Author), query) {
			filtered = append(filtered, book)
		}
	}
	return filtered
}

func filterUsers(users []*userModels.User, query string) []*userModels.User {
	query = strings.ToLower(query)
	filtered := make([]*userModels.User, 0, len(users))
	for _, user := range users {
		if strings.Contains(strings.ToLower(user.Name), query) ||
			strings.Contains(strings.ToLower(user.Email), query) {
			filtered = append(filtered, user)
		}
	}
	return filtered
}

func filterLoans(loans []*loanModels.Loan, query, statusFilter string) []*loanModels.Loan {
	query = strings.ToLower(query)
	filtered := make([]*loanModels.Loan, 0, len(loans))

	for _, loan := range loans {
		if statusFilter != "" && string(loan.Status) != statusFilter {
			continue
		}

		if query == "" {
			filtered = append(filtered, loan)
			continue
		}

		if strings.Contains(strings.ToLower(strconv.FormatInt(loan.ID, 10)), query) ||
			strings.Contains(strings.ToLower(strconv.FormatInt(loan.BookId, 10)), query) ||
			strings.Contains(strings.ToLower(strconv.FormatInt(loan.UserId, 10)), query) {
			filtered = append(filtered, loan)
		}
	}

	return filtered
}
