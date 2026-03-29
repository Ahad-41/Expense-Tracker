package cmd

import (
	"expense-tracker/expense"
	"expense-tracker/repo"
)

func Execute() {
	// Initialize Repository (JSON file adapter)
	jsonRepo := repo.NewJSONRepo("expenses.json")

	// Initialize Service (Business Logic)
	expenseService := expense.NewExpenseService(jsonRepo)

	// Initialize UI (CLI Handler)
	handler := NewHandler(expenseService)

	// Run application
	handler.Run()
}
