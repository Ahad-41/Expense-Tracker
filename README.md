# 💰 Expense Tracker CLI

[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?style=for-the-badge&logo=go)](https://golang.org/)
[![Architecture](https://img.shields.io/badge/Architecture-DDD%20%2F%20Hexagonal-FF69B4?style=for-the-badge)](https://en.wikipedia.org/wiki/Hexagonal_architecture_(software))
[![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)](https://opensource.org/licenses/MIT)

A robust, thread-safe Command-Line Interface (CLI) application for managing personal expenses. Built with **Go** using **Domain-Driven Design (DDD)** and **Hexagonal Architecture** principles for maximum maintainability and testability.

---

## ✨ Features

- ➕ **Add Expenses:** Quickly record new expenses with descriptions, amounts, and categories.
- 📋 **List View:** View all recorded expenses in a clean, tabular format.
- 📊 **Smart Summaries:** Get total spending summaries or filter by specific months.
- 📑 **Categorization:** Organize your spending with custom categories (default: General).
- 🎯 **Budget Management:** Set monthly budgets and get real-time warnings when you exceed them.
- 🔄 **Safe Persistence:** Thread-safe JSON storage with atomic file operations to prevent data corruption.
- 📤 **Data Export:** Export your entire expense history to CSV for further analysis in Excel or Sheets.
- 🛠️ **Full CRUD:** Easily update or delete existing expense records by ID.

---

## 🏗️ Architecture Overview

The project follows the **Hexagonal Architecture** (Ports and Adapters) pattern, ensuring the business logic remains independent of external concerns like storage or the CLI interface.

```text
├── cmd/               # Presentation Layer (CLI Handlers & Flags)
├── domain/            # Core Domain Models & Interfaces (Expense, Repository)
├── expense/           # Application Layer (Business Logic & Use Cases)
├── repo/              # Infrastructure Layer (JSON/CSV Persistence Adapters)
├── main.go            # Application Entrypoint
└── expenses.json      # Default Data Storage
```

### 🔄 Data Flow
```mermaid
graph LR
    User[User/CLI] --> Handler[CLI Handler]
    Handler --> Service[Expense Service]
    Service --> Domain[Domain Model]
    Service --> Repo[Repository Adapter]
    Repo --> File[(JSON Storage)]
```

---

## 🚀 Getting Started

### Prerequisites
- [Go](https://golang.org/dl/) 1.24 or higher installed.

### Installation
1. Clone the repository:
   ```bash
   git clone <your-repo-url>
   cd "Expense Tracker"
   ```
2. Install dependencies:
   ```bash
   go mod tidy
   ```

### Running the Application
You can run the application directly using `go run`:
```bash
go run main.go <command> [arguments]
```
*Or build it for faster access:*
```bash
go build -o expense-tracker
./expense-tracker <command> [arguments]
```

---

## 🛠️ Usage Examples

### 1. Adding Expenses
```bash
./expense-tracker add --description "Grocery shopping" --amount 55.50 --category "Food"
./expense-tracker add --description "Internet Bill" --amount 30.00 --category "Utilities"
```

### 2. Listing Expenses
```bash
./expense-tracker list
./expense-tracker list --category "Food"
```

### 3. Expense Summaries
```bash
./expense-tracker summary             # Total of all expenses
./expense-tracker summary --month 3   # Total for March
```

### 4. Budgeting
```bash
./expense-tracker budget --set 500    # Set monthly budget to $500
./expense-tracker budget              # View current month's budget status
```

### 5. Managing Records
```bash
./expense-tracker delete --id 2
./expense-tracker update --id 1 --amount 60.00
```

### 6. Exporting Data
```bash
./expense-tracker export --file my_expenses.csv
```

---

## 🔗 Project Roadmap
This project is part of the [roadmap.sh](https://roadmap.sh/projects/expense-tracker) backend projects.

---