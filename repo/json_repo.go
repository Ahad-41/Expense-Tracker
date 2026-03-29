package repo

import (
	"encoding/json"
	"errors"
	"expense-tracker/domain"
	"fmt"
	"os"
	"sync"
	"time"
)

type JSONRepo struct {
	filePath string
	mutex    sync.RWMutex
}

type dataWrapper struct {
	Expenses []domain.Expense       `json:"expenses"`
	Budgets  []domain.MonthlyBudget `json:"budgets,omitempty"`
	LastID   int                    `json:"last_id"`
}

func NewJSONRepo(filePath string) *JSONRepo {
	return &JSONRepo{filePath: filePath}
}

func (r *JSONRepo) load() (*dataWrapper, error) {
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return &dataWrapper{Expenses: []domain.Expense{}, LastID: 0}, nil
		}
		return nil, fmt.Errorf("could not read file: %w", err)
	}

	var wrapper dataWrapper
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return nil, fmt.Errorf("could not unmarshal JSON: %w", err)
	}

	return &wrapper, nil
}

func (r *JSONRepo) save(wrapper *dataWrapper) error {
	data, err := json.MarshalIndent(wrapper, "", "  ")
	if err != nil {
		return fmt.Errorf("could not marshal JSON: %w", err)
	}

	if err := os.WriteFile(r.filePath, data, 0644); err != nil {
		return fmt.Errorf("could not write file: %w", err)
	}

	return nil
}

func (r *JSONRepo) Create(expense *domain.Expense) (int, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	wrapper, err := r.load()
	if err != nil {
		return 0, err
	}

	wrapper.LastID++
	expense.ID = wrapper.LastID
	if expense.Date.IsZero() {
		expense.Date = time.Now()
	}

	wrapper.Expenses = append(wrapper.Expenses, *expense)
	if err := r.save(wrapper); err != nil {
		return 0, err
	}

	return expense.ID, nil
}

func (r *JSONRepo) Update(expense *domain.Expense) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	wrapper, err := r.load()
	if err != nil {
		return err
	}

	for i, e := range wrapper.Expenses {
		if e.ID == expense.ID {
			wrapper.Expenses[i] = *expense
			return r.save(wrapper)
		}
	}

	return errors.New("expense not found")
}

func (r *JSONRepo) Delete(id int) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	wrapper, err := r.load()
	if err != nil {
		return err
	}

	for i, e := range wrapper.Expenses {
		if e.ID == id {
			wrapper.Expenses = append(wrapper.Expenses[:i], wrapper.Expenses[i+1:]...)
			return r.save(wrapper)
		}
	}

	return errors.New("expense not found")
}

func (r *JSONRepo) GetAll() ([]domain.Expense, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	wrapper, err := r.load()
	if err != nil {
		return nil, err
	}
	return wrapper.Expenses, nil
}

func (r *JSONRepo) GetByID(id int) (*domain.Expense, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	wrapper, err := r.load()
	if err != nil {
		return nil, err
	}

	for _, e := range wrapper.Expenses {
		if e.ID == id {
			return &e, nil
		}
	}

	return nil, errors.New("expense not found")
}

func (r *JSONRepo) GetSummary(month int, year int) (float64, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	wrapper, err := r.load()
	if err != nil {
		return 0, err
	}

	var total float64
	for _, e := range wrapper.Expenses {
		if (month == 0 || int(e.Date.Month()) == month) && (year == 0 || e.Date.Year() == year) {
			total += e.Amount
		}
	}
	return total, nil
}

func (r *JSONRepo) GetBudget(month int, year int) (float64, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	wrapper, err := r.load()
	if err != nil {
		return 0, err
	}

	for _, b := range wrapper.Budgets {
		if b.Month == month && b.Year == year {
			return b.Amount, nil
		}
	}
	return 0, nil
}

func (r *JSONRepo) SetBudget(month int, year int, amount float64) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	wrapper, err := r.load()
	if err != nil {
		return err
	}

	for i, b := range wrapper.Budgets {
		if b.Month == month && b.Year == year {
			wrapper.Budgets[i].Amount = amount
			return r.save(wrapper)
		}
	}

	wrapper.Budgets = append(wrapper.Budgets, domain.MonthlyBudget{Month: month, Year: year, Amount: amount})
	return r.save(wrapper)
}
