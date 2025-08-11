package config

import "github.com/jvkra/akira-api/repositories"

type Repositories struct {
	UserRepository    repositories.UserRepository
	OrderRepository   repositories.OrderRepository
	AddressRepository repositories.AddressRepository
	ProductRepository repositories.ProductRepository
}
