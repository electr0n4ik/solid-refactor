package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

type Order struct {
	ID       int
	Customer string
	Products string
	Total    float64
	Status   string
}

type RepositoryInitializer interface {
	Init() error
}

type RepositoryWriter interface {
	CreateOrder(order Order) error
}

type SQLiteRepo struct {
	db *sql.DB
}

func NewSQLiteRepo(db *sql.DB) *SQLiteRepo {
	return &SQLiteRepo{db: db}
}

func (r *SQLiteRepo) Init() error {
	_, err := r.db.Exec(`
		CREATE TABLE IF NOT EXISTS orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			customer TEXT NOT NULL,
			products TEXT NOT NULL,
			total REAL NOT NULL,
			status TEXT NOT NULL
		)`)
	return err
}

func (r *SQLiteRepo) CreateOrder(order Order) error {
	_, err := r.db.Exec(
		"INSERT INTO orders (customer, products, total, status) VALUES (?, ?, ?, ?)",
		order.Customer,
		order.Products,
		order.Total,
		order.Status,
	)
	return err
}

type Notifier interface {
	Send(customer string)
}

type EmailSender struct{}

func (s *EmailSender) Send(customer string) {
	fmt.Printf("Email уведомление отправлено клиенту %s\n", customer)
}

type SMSSender struct{}

func (s *SMSSender) Send(customer string) {
	fmt.Printf("SMS уведомление отправлено клиенту %s\n", customer)
}

type OrderService struct {
	repo     RepositoryWriter
	notifier Notifier
}

func NewOrderService(repo RepositoryWriter, notifier Notifier) *OrderService {
	return &OrderService{repo: repo, notifier: notifier}
}

func (s *OrderService) CreateOrder(customer string, products []string, total float64) error {
	order := Order{
		Customer: customer,
		Products: fmt.Sprintf("%v", products),
		Total:    total,
		Status:   "pending",
	}

	if err := s.repo.CreateOrder(order); err != nil {
		return err
	}

	s.notifier.Send(customer)
	return nil
}

func main() {
	db, err := sql.Open("sqlite3", "orders.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := NewSQLiteRepo(db)
	if err := repo.Init(); err != nil {
		log.Fatal(err)
	}

	emailService := NewOrderService(repo, &EmailSender{})
	if err := emailService.CreateOrder("Иван", []string{"apple", "banana"}, 10.5); err != nil {
		log.Fatal(err)
	}

	smsService := NewOrderService(repo, &SMSSender{})
	if err := smsService.CreateOrder("Мария", []string{"orange"}, 5.25); err != nil {
		log.Fatal(err)
	}
}
