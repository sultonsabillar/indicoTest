package services

import (
	"errors"
	"time"

	"indico-test/internal/database"
	"indico-test/internal/repository"
)

type OrderService struct {
	productRepo *repository.ProductRepository
	orderRepo   *repository.OrderRepository
}

func NewOrderService(productRepo *repository.ProductRepository, orderRepo *repository.OrderRepository) *OrderService {
	return &OrderService{
		productRepo: productRepo,
		orderRepo:   orderRepo,
	}
}

// CreateOrderRequest represents the request to create an order
type CreateOrderRequest struct {
	ProductID uint   `json:"product_id" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required,min=1"`
	BuyerID   string `json:"buyer_id" binding:"required"`
}

// CreateOrder creates a new order with stock validation
func (s *OrderService) CreateOrder(req *CreateOrderRequest) (*database.Order, error) {
	// Validate product exists
	product, err := s.productRepo.GetProduct(req.ProductID)
	if err != nil {
		return nil, errors.New("PRODUCT_NOT_FOUND")
	}

	// Check if stock is available
	if product.Stock < req.Quantity {
		return nil, errors.New("OUT_OF_STOCK")
	}

	// Reserve stock (thread-safe)
	if err := s.productRepo.ReserveStock(req.ProductID, req.Quantity); err != nil {
		return nil, err
	}

	// Create order
	order := &database.Order{
		ProductID: req.ProductID,
		BuyerID:   req.BuyerID,
		Quantity:  req.Quantity,
		Status:    "CONFIRMED",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.orderRepo.CreateOrder(order); err != nil {
		return nil, err
	}

	return order, nil
}

// GetOrder retrieves an order by ID
func (s *OrderService) GetOrder(id uint) (*database.Order, error) {
	return s.orderRepo.GetOrder(id)
}
