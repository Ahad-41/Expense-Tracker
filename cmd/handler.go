package cmd

import (
	"expense-tracker/expense"
	"flag"
	"fmt"
	"os"
	"text/tabwriter"
	"time"
)

type Handler struct {
	service expense.Service
}

func NewHandler(service expense.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Run() {
	if len(os.Args) < 2 {
		h.printUsage()
		return
	}

	command := os.Args[1]

	switch command {
	case "add":
		h.handleAdd()
	case "list":
		h.handleList()
	case "summary":
		h.handleSummary()
	case "delete":
		h.handleDelete()
	case "update":
		h.handleUpdate()
	case "export":
		h.handleExport()
	case "budget":
		h.handleBudget()
	default:
		fmt.Printf("Unknown command: %s\n", command)
		h.printUsage()
	}
}

func (h *Handler) printUsage() {
	fmt.Println("Usage: expense-tracker <command> [arguments]")
	fmt.Println("\nCommands:")
	fmt.Println("  add      Add a new expense")
	fmt.Println("  list     List all expenses")
	fmt.Println("  summary  Show summary of expenses")
	fmt.Println("  delete   Delete an expense")
	fmt.Println("  update   Update an expense")
	fmt.Println("  export   Export expenses to CSV")
	fmt.Println("  budget   Set or view monthly budget")
}

func (h *Handler) handleAdd() {
	addCmd := flag.NewFlagSet("add", flag.ExitOnError)
	desc := addCmd.String("description", "", "Description of the expense")
	amount := addCmd.Float64("amount", 0, "Amount of the expense")
	category := addCmd.String("category", "General", "Category of the expense")

	addCmd.Parse(os.Args[2:])

	if *desc == "" || *amount <= 0 {
		fmt.Println("Error: Description is required and amount must be positive.")
		addCmd.Usage()
		return
	}

	id, err := h.service.AddExpense(*desc, *amount, *category)
	if err != nil {
		fmt.Printf("Error adding expense: %v\n", err)
		return
	}

	fmt.Printf("Expense added successfully (ID: %d)\n", id)

	// Check budget
	exceeded, total, budget, _ := h.service.CheckBudget(0, 0)
	if exceeded {
		fmt.Printf("\n  WARNING: You have exceeded your budget for this month!")
		fmt.Printf("\n   Budget: $%.2f | Total Spent: $%.2f\n", budget, total)
	}
}

func (h *Handler) handleList() {
	listCmd := flag.NewFlagSet("list", flag.ExitOnError)
	category := listCmd.String("category", "", "Filter by category")

	listCmd.Parse(os.Args[2:])

	expenses, err := h.service.ListExpenses(*category)
	if err != nil {
		fmt.Printf("Error listing expenses: %v\n", err)
		return
	}

	if len(expenses) == 0 {
		fmt.Println("No expenses found.")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
	fmt.Fprintln(w, "ID\tDate\tDescription\tAmount\tCategory")

	for _, e := range expenses {
		fmt.Fprintf(w, "%d\t%s\t%s\t$%.2f\t%s\n",
			e.ID,
			e.Date.Format("2006-01-02"),
			e.Description,
			e.Amount,
			e.Category,
		)
	}
	w.Flush()
}

func (h *Handler) handleSummary() {
	summaryCmd := flag.NewFlagSet("summary", flag.ExitOnError)
	month := summaryCmd.Int("month", 0, "Month to show summary for (1-12)")

	summaryCmd.Parse(os.Args[2:])

	if *month < 0 || *month > 12 {
		fmt.Println("Error: Month must be between 1 and 12.")
		return
	}

	if *month == 0 {
		total, err := h.service.GetTotalSummary()
		if err != nil {
			fmt.Printf("Error getting summary: %v\n", err)
			return
		}
		fmt.Printf("Total expenses: $%.2f\n", total)
	} else {
		total, err := h.service.GetMonthlySummary(*month, time.Now().Year())
		if err != nil {
			fmt.Printf("Error getting summary: %v\n", err)
			return
		}
		monthName := time.Month(*month).String()
		fmt.Printf("Total expenses for %s: $%.2f\n", monthName, total)
	}
}

func (h *Handler) handleDelete() {
	deleteCmd := flag.NewFlagSet("delete", flag.ExitOnError)
	id := deleteCmd.Int("id", 0, "ID of the expense to delete")

	deleteCmd.Parse(os.Args[2:])

	if *id <= 0 {
		fmt.Println("Error: Valid ID is required.")
		deleteCmd.Usage()
		return
	}

	err := h.service.DeleteExpense(*id)
	if err != nil {
		fmt.Printf("Error deleting expense: %v\n", err)
		return
	}

	fmt.Println("Expense deleted successfully")
}

func (h *Handler) handleUpdate() {
	updateCmd := flag.NewFlagSet("update", flag.ExitOnError)
	id := updateCmd.Int("id", 0, "ID of the expense to update")
	desc := updateCmd.String("description", "", "New description")
	amount := updateCmd.Float64("amount", 0, "New amount")
	category := updateCmd.String("category", "", "New category")

	updateCmd.Parse(os.Args[2:])

	if *id <= 0 {
		fmt.Println("Error: Valid ID is required.")
		updateCmd.Usage()
		return
	}

	err := h.service.UpdateExpense(*id, *desc, *amount, *category)
	if err != nil {
		fmt.Printf("Error updating expense: %v\n", err)
		return
	}

	fmt.Println("Expense updated successfully")
}

func (h *Handler) handleExport() {
	exportCmd := flag.NewFlagSet("export", flag.ExitOnError)
	filename := exportCmd.String("file", "expenses.csv", "Filename for the CSV export")

	exportCmd.Parse(os.Args[2:])

	err := h.service.ExportToCSV(*filename)
	if err != nil {
		fmt.Printf("Error exporting expenses: %v\n", err)
		return
	}

	fmt.Printf("Expenses exported successfully to %s\n", *filename)
}

func (h *Handler) handleBudget() {
	budgetCmd := flag.NewFlagSet("budget", flag.ExitOnError)
	amount := budgetCmd.Float64("set", 0, "Set monthly budget")
	month := budgetCmd.Int("month", int(time.Now().Month()), "Month for budget (default current)")

	budgetCmd.Parse(os.Args[2:])

	if *amount > 0 {
		err := h.service.SetMonthlyBudget(*month, time.Now().Year(), *amount)
		if err != nil {
			fmt.Printf("Error setting budget: %v\n", err)
			return
		}
		fmt.Printf("Budget for %s set successfully: $%.2f\n", time.Month(*month), *amount)
	} else {
		// Just view budget
		exceeded, total, budget, err := h.service.CheckBudget(*month, time.Now().Year())
		if err != nil {
			fmt.Printf("Error checking budget: %v\n", err)
			return
		}
		if budget == 0 {
			fmt.Printf("No budget set for %s.\n", time.Month(*month))
		} else {
			fmt.Printf("Budget for %s: $%.2f\n", time.Month(*month), budget)
			fmt.Printf("Total spent: $%.2f\n", total)
			if exceeded {
				fmt.Println("⚠️  Status: Over budget!")
			} else {
				fmt.Println("✅ Status: Within budget.")
			}
		}
	}
}
