package repositories

import (
	"github.com/jvkra/akira-api/models"
	"gorm.io/gorm"
)

type addressRepository struct {
	DB *gorm.DB
}

type AddressRepository interface {
	CreateAddress(*models.Address) error
	UpdateAddress(*models.Address) error
	DeleteAddress(*models.Address) error

	GetAddressesByCity(string) ([]models.Address, error)
	GetAddressesByState(string) ([]models.Address, error)
    GetCityAddressCount(string) (int64, error)
    GetStateAddressCount(string) (int64, error)
	//GetAllStates()
	//GetAllCities()
	//GetAllCountries()

	GetAddressByID(uint) (*models.Address, error)
	GetAddressesByUserID(uint) ([]models.Address, error)
}

func NewAddressRepository(db *gorm.DB) AddressRepository {
	return &addressRepository{
		DB: db,
	}
}

func (a *addressRepository) CreateAddress(address *models.Address) error {
	return a.DB.Create(address).Error
}

func (a *addressRepository) DeleteAddress(address *models.Address) error {
	return a.DB.Delete(address).Error
}

func (a *addressRepository) UpdateAddress(address *models.Address) error {
	return a.DB.Updates(address).Error
}

func (a *addressRepository) GetAddressByID(
	addressID uint,
) (*models.Address, error) {
	var address models.Address

	if err := a.DB.First(&address, addressID).Error; err != nil {
		return nil, err
	}

	return &address, nil
}

func (a *addressRepository) GetAddressesByUserID(
	userID uint,
) ([]models.Address, error) {
	var addresses []models.Address
	err := a.DB.Where("user_id = ?", userID).Find(&addresses).Error

	if err != nil {
		return nil, err
	}

	return addresses, nil
}

func (a *addressRepository) GetCityAddressCount(city string) (int64, error) {
    var cityAddressCount int64;
    err := a.DB.Where("city = ?", city).Count(&cityAddressCount).Error

    if err != nil {
        return 0, err
    }

    return cityAddressCount, nil
}

func (a *addressRepository) GetStateAddressCount(state string) (int64, error) {
    var stateAddressCount int64;
    err := a.DB.Where("state = ?", state).Count(&stateAddressCount).Error

    if err != nil {
        return 0, err
    }

    return stateAddressCount, nil
}

func (a *addressRepository) GetAddressesByCity(
	city string,
) ([]models.Address, error) {
	var addresses []models.Address
	err := a.DB.Where("city = ?", city).Find(&addresses).Error

	if err != nil {
		return nil, err
	}

	return addresses, nil
}

func (a *addressRepository) GetAddressesByState(
	state string,
) ([]models.Address, error) {
	var addresses []models.Address
	err := a.DB.Where("state = ?", state).Find(&addresses).Error

	if err != nil {
		return nil, err
	}

	return addresses, nil
}
