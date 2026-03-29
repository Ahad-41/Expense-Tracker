package expense

import (
	"expense-tracker/domain"
)

type Repository interface {
	Create(expense *domain.Expense) (int, error)
	Update(expense *domain.Expense) error
	Delete(id int) error
	GetAll() ([]domain.Expense, error)
	GetByID(id int) (*domain.Expense, error)
	GetSummary(month int, year int) (float64, error)
	GetBudget(month int, year int) (float64, error)
	SetBudget(month int, year int, amount float64) error
}

type Service interface {
	AddExpense(description string, amount float64, category string) (int, error)
	UpdateExpense(id int, description string, amount float64, category string) error
	DeleteExpense(id int) error
	ListExpenses(category string) ([]domain.Expense, error)
	GetTotalSummary() (float64, error)
	GetMonthlySummary(month int, year int) (float64, error)
	SetMonthlyBudget(month int, year int, amount float64) error
	CheckBudget(month int, year int) (bool, float64, float64, error)
	ExportToCSV(filename string) error
}
