package model

import "time"

type OrderStatus int8

const (
	OrderStatusPending  OrderStatus = iota // 0 the order has not been paid or cancelled
	OrderStatusPaid                        // 1 the order has been paid
	OrderStatusCanceled                    // 2 the order has been canceled
)

type Product struct {
	Id        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string    `json:"name" gorm:"type:varchar(128);not null"`
	Stock     int       `json:"stock" gorm:"not null;default:0"`
	Price     float64   `json:"price" gorm:"type:decimal(10,2);not null"`
	CreatedAt time.Time `json:"created_at"`
}

func (Product) TableName() string {
	return "products"
}

type Order struct {
	Id        int64       `json:"id" gorm:"primaryKey;autoIncrement"`
	ProductId int64       `json:"product_id" gorm:"not null;index:idx_product_user,priority:1"`
	UserId    int64       `json:"user_id" gorm:"not null;index:idx_product_user,priority:2"`
	Status    OrderStatus `json:"status" gorm:"type:tinyint;not null;default:0"`
	CreatedAt time.Time   `json:"created_at"`
}

func (Order) TableName() string {
	return "orders"
}
