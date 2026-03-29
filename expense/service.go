package expense

import (
	"encoding/csv"
	"expense-tracker/domain"
	"fmt"
	"os"
	"strconv"
	"time"
)

type ExpenseService struct {
	repo Repository
}

func NewExpenseService(repo Repository) *ExpenseService {
	return &ExpenseService{repo: repo}
}

func (s *ExpenseService) AddExpense(description string, amount float64, category string) (int, error) {
	if amount <= 0 {
		return 0, fmt.Errorf("amount must be greater than zero")
	}

	expense := &domain.Expense{
		Description: description,
		Amount:      amount,
		Category:    category,
		Date:        time.Now(),
	}

	return s.repo.Create(expense)
}

func (s *ExpenseService) UpdateExpense(id int, description string, amount float64, category string) error {
	expense, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if description != "" {
		expense.Description = description
	}
	if amount != 0 {
		if amount <= 0 {
			return fmt.Errorf("amount must be greater than zero")
		}
		expense.Amount = amount
	}
	if category != "" {
		expense.Category = category
	}

	return s.repo.Update(expense)
}

func (s *ExpenseService) DeleteExpense(id int) error {
	return s.repo.Delete(id)
}

func (s *ExpenseService) ListExpenses(category string) ([]domain.Expense, error) {
	all, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}

	if category == "" {
		return all, nil
	}

	filtered := []domain.Expense{}
	for _, e := range all {
		if e.Category == category {
			filtered = append(filtered, e)
		}
	}
	return filtered, nil
}

func (s *ExpenseService) GetTotalSummary() (float64, error) {
	return s.repo.GetSummary(0, 0)
}

func (s *ExpenseService) GetMonthlySummary(month int, year int) (float64, error) {
	if year == 0 {
		year = time.Now().Year()
	}
	return s.repo.GetSummary(month, year)
}

func (s *ExpenseService) SetMonthlyBudget(month int, year int, amount float64) error {
	if year == 0 {
		year = time.Now().Year()
	}
	return s.repo.SetBudget(month, year, amount)
}

func (s *ExpenseService) CheckBudget(month int, year int) (bool, float64, float64, error) {
	if year == 0 {
		year = time.Now().Year()
	}
	if month == 0 {
		month = int(time.Now().Month())
	}

	budget, err := s.repo.GetBudget(month, year)
	if err != nil {
		return false, 0, 0, err
	}

	if budget == 0 {
		return false, 0, 0, nil
	}

	total, err := s.repo.GetSummary(month, year)
	if err != nil {
		return false, 0, budget, err
	}

	return total > budget, total, budget, nil
}

func (s *ExpenseService) ExportToCSV(filename string) error {
	expenses, err := s.repo.GetAll()
	if err != nil {
		return err
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Writing header
	writer.Write([]string{"ID", "Date", "Description", "Amount", "Category"})

	for _, e := range expenses {
		row := []string{
			strconv.Itoa(e.ID),
			e.Date.Format("2006-01-02"),
			e.Description,
			fmt.Sprintf("%.2f", e.Amount),
			e.Category,
		}
		writer.Write(row)
	}

	return nil
}
