package httpapi

import (
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"financial-control/internal/csvsafe"
	"financial-control/internal/dashboard"
	"financial-control/internal/planning"
	"financial-control/internal/reports"
	"financial-control/internal/transactions"
	"github.com/gin-gonic/gin"
)

type originUpdateRequest struct {
	InitialBalanceCents int64 `json:"initial_balance_cents"`
}

type categoryRequest struct {
	Name string `json:"name" binding:"required"`
}

type transactionRequest struct {
	OriginCode          string  `json:"origin_code"`
	Type                string  `json:"type"`
	Class               string  `json:"class"`
	CategoryID          int64   `json:"category_id"`
	Description         string  `json:"description"`
	ExpectedAmountCents int64   `json:"expected_amount_cents"`
	ExpectedDate        string  `json:"expected_date"`
	RealizedAmountCents *int64  `json:"realized_amount_cents"`
	RealizedDate        *string `json:"realized_date"`
	Status              string  `json:"status"`
}

type confirmRequest struct {
	RealizedAmountCents int64  `json:"realized_amount_cents"`
	RealizedDate        string `json:"realized_date"`
}

type recurrenceRequest struct {
	OriginCode          string `json:"origin_code"`
	Type                string `json:"type"`
	Description         string `json:"description"`
	CategoryID          int64  `json:"category_id"`
	ExpectedAmountCents int64  `json:"expected_amount_cents"`
	DayOfMonth          int    `json:"day_of_month"`
	StartMonth          string `json:"start_month"`
	EndMonth            string `json:"end_month"`
}

type recurrenceUpdateRequest struct {
	Scope               string `json:"scope"`
	FromTransactionID   string `json:"from_transaction_id"`
	OriginCode          string `json:"origin_code"`
	Type                string `json:"type"`
	Description         string `json:"description"`
	CategoryID          int64  `json:"category_id"`
	ExpectedAmountCents int64  `json:"expected_amount_cents"`
	DayOfMonth          int    `json:"day_of_month"`
	StartMonth          string `json:"start_month"`
	EndMonth            string `json:"end_month"`
}

type recurrenceDeleteRequest struct {
	Scope             string `json:"scope"`
	FromTransactionID string `json:"from_transaction_id"`
}

type recurrenceStatusRequest struct {
	Active bool `json:"active"`
}

func NewRouter(store *transactions.Store, dashboardStore *dashboard.Store, planningStore *planning.Store, reportsStore *reports.Store) *gin.Engine {
	router := gin.Default()
	api := router.Group("/api")
	{
		api.GET("/origins", listOrigins(store))
		api.PUT("/origins/:code", updateOrigin(store))
		api.GET("/categories", listCategories(store))
		api.POST("/categories", createCategory(store))
		api.PATCH("/categories/:id", updateCategory(store))
		api.GET("/transactions", listTransactions(store))
		api.GET("/transactions.csv", exportTransactionsCSV(store))
		api.POST("/transactions", createTransaction(store))
		api.GET("/transactions/:id", getTransaction(store))
		api.PATCH("/transactions/:id", updateTransaction(store))
		api.DELETE("/transactions/:id", deleteTransaction(store))
		api.POST("/transactions/:id/confirm", confirmTransaction(store))
		api.GET("/recurrences", listRecurrences(store))
		api.POST("/recurrences", createRecurrence(store))
		api.POST("/recurrences/preview", previewRecurrences(store))
		api.POST("/recurrences/check-duplicate", checkDuplicateRecurrences(store))
		api.PATCH("/recurrences/:id/status", updateRecurrenceStatus(store))
		api.PUT("/recurrences/:id", updateRecurrenceModel(store))
		api.PATCH("/recurrences/:id", updateRecurrence(store))
		api.DELETE("/recurrences/:id", deleteRecurrence(store))
		api.GET("/dashboard", getDashboard(dashboardStore))
		api.POST("/budgets", createBudget(planningStore))
		api.PUT("/budgets/:id", updateBudget(planningStore))
		api.DELETE("/budgets/:id", deleteBudget(planningStore))
		api.PUT("/savings-goals", upsertGoal(planningStore))
		api.GET("/planning", getPlanning(planningStore))
		api.GET("/reports", getReports(reportsStore))
		api.GET("/reports.csv", exportReportsCSV(reportsStore))
	}
	serveStatic(router)
	return router
}

func listOrigins(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		origins, err := store.ListOrigins(c.Request.Context())
		if err != nil {
			writeInternalError(c, err)
			return
		}
		c.JSON(http.StatusOK, origins)
	}
}

func updateOrigin(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request originUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"body": "JSON inválido"}})
			return
		}
		origin, err := store.UpdateOrigin(c.Request.Context(), c.Param("code"), request.InitialBalanceCents)
		if err != nil {
			writeStoreError(c, err)
			return
		}
		c.JSON(http.StatusOK, origin)
	}
}

func listCategories(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		categories, err := store.ListCategories(c.Request.Context())
		if err != nil {
			writeInternalError(c, err)
			return
		}
		c.JSON(http.StatusOK, categories)
	}
}

func createCategory(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request categoryRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"name": "é obrigatório"}})
			return
		}
		category, err := store.CreateCategory(c.Request.Context(), request.Name)
		if err != nil {
			writeStoreError(c, err)
			return
		}
		c.JSON(http.StatusCreated, category)
	}
}

func updateCategory(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"id": "é inválido"}})
			return
		}
		var request categoryRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"name": "é obrigatório"}})
			return
		}
		category, err := store.UpdateCategory(c.Request.Context(), id, request.Name)
		if err != nil {
			writeStoreError(c, err)
			return
		}
		c.JSON(http.StatusOK, category)
	}
}

func listTransactions(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		categoryID, _ := strconv.ParseInt(c.Query("category_id"), 10, 64)
		filter := transactions.TransactionFilter{
			Month:        c.Query("month"),
			Origin:       c.Query("origin"),
			Type:         c.Query("type"),
			Class:        c.Query("class"),
			CategoryID:   categoryID,
			Status:       c.Query("status"),
			Search:       c.Query("search"),
			RecurrenceID: c.Query("recurrence_id"),
		}
		items, err := store.ListTransactions(c.Request.Context(), filter)
		if err != nil {
			writeInternalError(c, err)
			return
		}
		c.JSON(http.StatusOK, items)
	}
}

func createTransaction(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request transactionRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"body": "JSON inválido"}})
			return
		}
		transaction, err := store.CreateTransaction(c.Request.Context(), toTransactionInput(request))
		if err != nil {
			writeStoreError(c, err)
			return
		}
		c.JSON(http.StatusCreated, transaction)
	}
}

func getTransaction(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		transaction, err := store.GetTransaction(c.Request.Context(), c.Param("id"))
		if err != nil {
			writeStoreError(c, err)
			return
		}
		c.JSON(http.StatusOK, transaction)
	}
}

func updateTransaction(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request transactionRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"body": "JSON inválido"}})
			return
		}
		transaction, err := store.UpdateTransaction(c.Request.Context(), c.Param("id"), toTransactionInput(request))
		if err != nil {
			writeStoreError(c, err)
			return
		}
		c.JSON(http.StatusOK, transaction)
	}
}

func deleteTransaction(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := store.DeleteTransaction(c.Request.Context(), c.Param("id")); err != nil {
			writeStoreError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func confirmTransaction(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request confirmRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"body": "JSON inválido"}})
			return
		}
		transaction, err := store.ConfirmTransaction(c.Request.Context(), c.Param("id"), transactions.ConfirmInput(request))
		if err != nil {
			writeStoreError(c, err)
			return
		}
		c.JSON(http.StatusOK, transaction)
	}
}

func toTransactionInput(request transactionRequest) transactions.TransactionInput {
	return transactions.TransactionInput{
		OriginCode:          request.OriginCode,
		Type:                request.Type,
		Class:               request.Class,
		CategoryID:          request.CategoryID,
		Description:         request.Description,
		ExpectedAmountCents: request.ExpectedAmountCents,
		ExpectedDate:        request.ExpectedDate,
		RealizedAmountCents: request.RealizedAmountCents,
		RealizedDate:        request.RealizedDate,
		Status:              request.Status,
	}
}

func writeStoreError(c *gin.Context, err error) {
	var fieldErrors transactions.FieldErrors
	switch {
	case errors.As(err, &fieldErrors):
		c.JSON(http.StatusBadRequest, gin.H{"errors": fieldErrors})
	case errors.Is(err, transactions.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"errors": gin.H{"id": "não encontrado"}})
	default:
		writeInternalError(c, err)
	}
}

func writeInternalError(c *gin.Context, err error) {
	c.JSON(http.StatusInternalServerError, gin.H{"errors": gin.H{"server": err.Error()}})
}

func listRecurrences(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		recurrences, err := store.ListRecurrences(c.Request.Context())
		if err != nil {
			writeInternalError(c, err)
			return
		}
		c.JSON(http.StatusOK, recurrences)
	}
}

func createRecurrence(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request recurrenceRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"body": "JSON inválido"}})
			return
		}
		recurrence, err := store.CreateRecurrence(c.Request.Context(), toRecurrenceInput(request))
		if err != nil {
			writeStoreError(c, err)
			return
		}
		c.JSON(http.StatusCreated, recurrence)
	}
}

func updateRecurrence(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request recurrenceUpdateRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"body": "JSON inválido"}})
			return
		}
		recurrence, err := store.UpdateRecurrence(c.Request.Context(), c.Param("id"), toRecurrenceUpdateInput(request))
		if err != nil {
			writeStoreError(c, err)
			return
		}
		c.JSON(http.StatusOK, recurrence)
	}
}

func deleteRecurrence(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request recurrenceDeleteRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"body": "JSON inválido"}})
			return
		}
		if err := store.DeleteRecurrence(c.Request.Context(), c.Param("id"), transactions.RecurrenceDeleteInput(request)); err != nil {
			writeStoreError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func toRecurrenceInput(request recurrenceRequest) transactions.RecurrenceInput {
	return transactions.RecurrenceInput{
		OriginCode:          request.OriginCode,
		Type:                request.Type,
		Description:         request.Description,
		CategoryID:          request.CategoryID,
		ExpectedAmountCents: request.ExpectedAmountCents,
		DayOfMonth:          request.DayOfMonth,
		StartMonth:          request.StartMonth,
		EndMonth:            request.EndMonth,
	}
}

func toRecurrenceUpdateInput(request recurrenceUpdateRequest) transactions.RecurrenceUpdateInput {
	return transactions.RecurrenceUpdateInput{
		Scope:             request.Scope,
		FromTransactionID: request.FromTransactionID,
		RecurrenceInput: transactions.RecurrenceInput{
			OriginCode:          request.OriginCode,
			Type:                request.Type,
			Description:         request.Description,
			CategoryID:          request.CategoryID,
			ExpectedAmountCents: request.ExpectedAmountCents,
			DayOfMonth:          request.DayOfMonth,
			StartMonth:          request.StartMonth,
			EndMonth:            request.EndMonth,
		},
	}
}

func getDashboard(store *dashboard.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		result, err := store.Get(c.Request.Context(), c.Query("month"), c.Query("origin"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"query": err.Error()}})
			return
		}
		c.JSON(http.StatusOK, result)
	}
}

func exportTransactionsCSV(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		categoryID, _ := strconv.ParseInt(c.Query("category_id"), 10, 64)
		filter := transactions.TransactionFilter{
			Month:        c.Query("month"),
			Origin:       c.Query("origin"),
			Type:         c.Query("type"),
			Class:        c.Query("class"),
			CategoryID:   categoryID,
			Status:       c.Query("status"),
			Search:       c.Query("search"),
			RecurrenceID: c.Query("recurrence_id"),
		}
		items, err := store.ListTransactions(c.Request.Context(), filter)
		if err != nil {
			writeInternalError(c, err)
			return
		}

		c.Header("Content-Type", "text/csv; charset=utf-8")
		c.Header("Content-Disposition", `attachment; filename="transacoes.csv"`)
		c.Writer.Write([]byte("\xEF\xBB\xBF"))
		writer := csv.NewWriter(c.Writer)
		writer.Comma = ';'
		if err := writer.Write([]string{"Data", "Origem", "Tipo", "Classe", "Categoria", "Situação", "Descrição", "Valor", "Valor previsto", "Data prevista", "Valor realizado", "Data realizada"}); err != nil {
			writeInternalError(c, err)
			return
		}
		for _, item := range items {
			activeDate := item.ExpectedDate
			activeAmount := item.ExpectedAmountCents
			if item.Status == "realized" && item.RealizedDate != nil && item.RealizedAmountCents != nil {
				activeDate = *item.RealizedDate
				activeAmount = *item.RealizedAmountCents
			}
			row := []string{
				activeDate,
				strings.ToUpper(item.OriginCode),
				transactionTypeLabel(item.Type),
				transactionClassLabel(item.Class),
				spreadsheetSafe(item.CategoryName),
				transactionStatusLabel(item.Status),
				spreadsheetSafe(item.Description),
				centsToCSV(activeAmount),
				centsToCSV(item.ExpectedAmountCents),
				item.ExpectedDate,
				optionalCentsToCSV(item.RealizedAmountCents),
				optionalString(item.RealizedDate),
			}
			if err := writer.Write(row); err != nil {
				writeInternalError(c, err)
				return
			}
		}
		writer.Flush()
		if err := writer.Error(); err != nil {
			writeInternalError(c, err)
		}
	}
}

func transactionTypeLabel(value string) string {
	if value == "income" {
		return "Receita"
	}
	return "Despesa"
}

func transactionClassLabel(value string) string {
	if value == "fixed" {
		return "Fixo"
	}
	return "Variável"
}

func transactionStatusLabel(value string) string {
	if value == "pending" {
		return "Previsto"
	}
	return "Realizado"
}

func centsToCSV(value int64) string {
	return fmt.Sprintf("%d,%02d", value/100, value%100)
}

func optionalCentsToCSV(value *int64) string {
	if value == nil {
		return ""
	}
	return centsToCSV(*value)
}

func optionalString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func spreadsheetSafe(value string) string {
	return csvsafe.Text(value)
}

func createBudget(store *planning.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request planning.BudgetInput
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"body": "JSON inválido"}})
			return
		}
		budget, err := store.CreateBudget(c.Request.Context(), request)
		if err != nil {
			writePlanningError(c, err)
			return
		}
		c.JSON(http.StatusCreated, budget)
	}
}

func updateBudget(store *planning.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"id": "é inválido"}})
			return
		}
		var request planning.BudgetInput
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"body": "JSON inválido"}})
			return
		}
		budget, err := store.UpdateBudget(c.Request.Context(), id, request)
		if err != nil {
			writePlanningError(c, err)
			return
		}
		c.JSON(http.StatusOK, budget)
	}
}

func deleteBudget(store *planning.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"id": "é inválido"}})
			return
		}
		if err := store.DeleteBudget(c.Request.Context(), id); err != nil {
			writePlanningError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func upsertGoal(store *planning.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request planning.GoalInput
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"body": "JSON inválido"}})
			return
		}
		goal, err := store.UpsertGoal(c.Request.Context(), request)
		if err != nil {
			writePlanningError(c, err)
			return
		}
		c.JSON(http.StatusOK, goal)
	}
}

func writePlanningError(c *gin.Context, err error) {
	var fieldErrors planning.FieldErrors
	switch {
	case errors.As(err, &fieldErrors):
		c.JSON(http.StatusBadRequest, gin.H{"errors": fieldErrors})
	case errors.Is(err, planning.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"errors": gin.H{"id": "não encontrado"}})
	default:
		writeInternalError(c, err)
	}
}

func previewRecurrences(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request recurrenceRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"body": "JSON inválido"}})
			return
		}
		items, err := store.PreviewRecurrences(c.Request.Context(), toRecurrenceInput(request))
		if err != nil {
			writeStoreError(c, err)
			return
		}
		c.JSON(http.StatusOK, items)
	}
}

func checkDuplicateRecurrences(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request recurrenceRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"body": "JSON inválido"}})
			return
		}
		items, err := store.FindDuplicateRecurrences(c.Request.Context(), toRecurrenceInput(request))
		if err != nil {
			writeStoreError(c, err)
			return
		}
		c.JSON(http.StatusOK, items)
	}
}

func updateRecurrenceStatus(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request recurrenceStatusRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"body": "JSON inválido"}})
			return
		}
		recurrence, err := store.SetRecurrenceActive(c.Request.Context(), c.Param("id"), request.Active)
		if err != nil {
			writeStoreError(c, err)
			return
		}
		c.JSON(http.StatusOK, recurrence)
	}
}

func updateRecurrenceModel(store *transactions.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request recurrenceRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"body": "JSON inválido"}})
			return
		}
		recurrence, err := store.UpdateRecurrenceModel(c.Request.Context(), c.Param("id"), toRecurrenceInput(request))
		if err != nil {
			writeStoreError(c, err)
			return
		}
		c.JSON(http.StatusOK, recurrence)
	}
}

func getPlanning(store *planning.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		month := c.Query("month")
		if month == "" {
			month = time.Now().Format("2006-01")
		}
		result, err := store.GetPlanning(c.Request.Context(), month, c.Query("origin"))
		if err != nil {
			writePlanningError(c, err)
			return
		}
		c.JSON(http.StatusOK, result)
	}
}

func getReports(store *reports.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		month := c.Query("month")
		if month == "" {
			month = time.Now().Format("2006-01")
		}
		report, err := store.Get(c.Request.Context(), month, c.Query("origin"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"errors": gin.H{"query": err.Error()}})
			return
		}
		c.JSON(http.StatusOK, report)
	}
}

func exportReportsCSV(store *reports.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		month := c.Query("month")
		if month == "" {
			month = time.Now().Format("2006-01")
		}
		c.Header("Content-Type", "text/csv; charset=utf-8")
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="relatorio-%s.csv"`, month))
		if err := store.WriteCSV(c.Request.Context(), month, c.Query("origin"), c.Writer); err != nil {
			writeInternalError(c, err)
		}
	}
}
