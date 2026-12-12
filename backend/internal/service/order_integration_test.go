package service

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/gorm"

	"order-management/internal/config"
	"order-management/internal/database"
	"order-management/internal/model"
	"order-management/migrations"
)

func openIntegrationTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	if os.Getenv("INTEGRATION_TEST") != "1" && os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("set INTEGRATION_TEST=1 or TEST_DATABASE_URL to run PostgreSQL integration tests")
	}

	_ = godotenv.Load("../../.env")
	if dsn := os.Getenv("TEST_DATABASE_URL"); dsn != "" {
		t.Setenv("DATABASE_URL", dsn)
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config for integration test: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	db, err := database.Connect(ctx, cfg)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(func() {
		_ = database.Close(db)
	})

	if _, err := database.MigrateUp(ctx, db, migrations.Files); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}

	return db
}

func cleanupOrderTestRows(t *testing.T, db *gorm.DB, userID int64, productIDs ...int64) {
	t.Helper()
	t.Cleanup(func() {
		_ = db.Exec("DELETE FROM order_items WHERE order_id IN (SELECT id FROM orders WHERE user_id = ?)", userID).Error
		_ = db.Exec("DELETE FROM orders WHERE user_id = ?", userID).Error
		if len(productIDs) > 0 {
			_ = db.Exec("DELETE FROM products WHERE id IN ?", productIDs).Error
		}
		_ = db.Exec("DELETE FROM users WHERE id = ?", userID).Error
	})
}

func TestOrderIntegrationTransactionsAndConcurrency(t *testing.T) {
	db := openIntegrationTestDB(t)
	ctx := context.Background()

	user := model.User{Name: "Integration Tester", Email: "it-" + time.Now().Format("150405.000000") + "@example.com"}
	if err := db.WithContext(ctx).Create(&user).Error; err != nil {
		t.Fatalf("create test user: %v", err)
	}

	p1 := model.Product{Name: "IT Keyboard", Price: 150000, Stock: 5}
	p2 := model.Product{Name: "IT Mouse", Price: 75000, Stock: 2}
	if err := db.WithContext(ctx).Create(&p1).Error; err != nil {
		t.Fatalf("create test product 1: %v", err)
	}
	if err := db.WithContext(ctx).Create(&p2).Error; err != nil {
		t.Fatalf("create test product 2: %v", err)
	}
	cleanupOrderTestRows(t, db, user.ID, p1.ID, p2.ID)

	orderSvc := NewOrderService(NewGORMOrderRepository(db))
	productSvc := NewProductService(NewGORMProductRepository(db))

	// TC-04: Multi-item rollback when second item lacks stock (zero partial deduction on p1).
	_, err := orderSvc.CreateOrder(ctx, CreateOrderInput{
		UserID: user.ID,
		Items: []CreateOrderItemInput{
			{ProductID: p1.ID, Quantity: 2},
			{ProductID: p2.ID, Quantity: 5},
		},
	})
	if !errors.As(err, new(*InsufficientStockError)) {
		t.Fatalf("expected InsufficientStockError on multi-item failure, got %v", err)
	}

	gotP1, err := productSvc.GetProduct(ctx, p1.ID)
	if err != nil {
		t.Fatalf("GetProduct p1: %v", err)
	}
	if gotP1.Stock != 5 {
		t.Fatalf("p1 stock changed after rollback: got %d, want 5", gotP1.Stock)
	}

	// TC-08 & Section 4 Concurrency Test: stock=5, 2 goroutines each request quantity=4.
	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	createdIDs := make(chan int64, 2)

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			detail, createErr := orderSvc.CreateOrder(ctx, CreateOrderInput{
				UserID: user.ID,
				Items:  []CreateOrderItemInput{{ProductID: p1.ID, Quantity: 4}},
			})
			if createErr != nil {
				errs <- createErr
				return
			}
			createdIDs <- detail.ID
		}()
	}

	close(start)
	wg.Wait()
	close(errs)
	close(createdIDs)

	var successes []int64
	for id := range createdIDs {
		successes = append(successes, id)
	}
	var failures []error
	for e := range errs {
		failures = append(failures, e)
	}

	if len(successes) != 1 || len(failures) != 1 {
		t.Fatalf("expected 1 success and 1 failure, got %d successes and %d failures (%v)", len(successes), len(failures), failures)
	}
	if !errors.As(failures[0], new(*InsufficientStockError)) {
		t.Fatalf("expected InsufficientStockError for losing goroutine, got %v", failures[0])
	}

	gotP1, err = productSvc.GetProduct(ctx, p1.ID)
	if err != nil {
		t.Fatalf("GetProduct p1 after concurrency: %v", err)
	}
	if gotP1.Stock != 1 {
		t.Fatalf("expected p1 stock = 1, got %d", gotP1.Stock)
	}

	// TC-09: Updating product price does not alter historical order unit_price or total_amount.
	if _, err := productSvc.UpdateProduct(ctx, p1.ID, UpdateProductInput{
		Name:  p1.Name,
		Price: int64Ptr(200000),
		Stock: intPtr(gotP1.Stock),
	}); err != nil {
		t.Fatalf("UpdateProduct price: %v", err)
	}

	orderDetail, err := orderSvc.GetOrder(ctx, successes[0])
	if err != nil {
		t.Fatalf("GetOrder: %v", err)
	}
	if orderDetail.Items[0].UnitPrice != 150000 || orderDetail.TotalAmount != 600000 {
		t.Fatalf("historical order snapshot mutated: %+v", orderDetail)
	}

	// TC-05 & TC-06: Concurrent cancellations restore stock strictly once.
	cancelStart := make(chan struct{})
	var cancelWG sync.WaitGroup
	cancelErrs := make(chan error, 5)
	for i := 0; i < 5; i++ {
		cancelWG.Add(1)
		go func() {
			defer cancelWG.Done()
			<-cancelStart
			_, cancelErr := orderSvc.CancelOrder(ctx, successes[0])
			if cancelErr != nil {
				cancelErrs <- cancelErr
			}
		}()
	}
	close(cancelStart)
	cancelWG.Wait()
	close(cancelErrs)

	for cancelErr := range cancelErrs {
		t.Fatalf("unexpected concurrent cancel error: %v", cancelErr)
	}

	gotP1, err = productSvc.GetProduct(ctx, p1.ID)
	if err != nil {
		t.Fatalf("GetProduct p1 after cancel: %v", err)
	}
	if gotP1.Stock != 5 {
		t.Fatalf("expected stock restored once to 5, got %d", gotP1.Stock)
	}
}
