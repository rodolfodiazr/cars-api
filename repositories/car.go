package repositories

import (
	c "cars/car"
	e "cars/pkg/errors"
	"cars/pkg/utils"
	"strings"
	"sync"
)

// CarRepository defines methods for managing car persistence.
type CarRepository interface {
	Find(id string) (c.Car, error)
	List(filters c.CarFilters) (c.Cars, error)
	Create(car *c.Car) error
	PartialUpdate(params c.UpdateCarParams) (c.Car, error)
	Update(car *c.Car) error
	Delete(id string) error
}

// DefaultCarRepository is an in-memory implementation of CarRepository.
type DefaultCarRepository struct {
	cars map[string]c.Car
	mu   sync.RWMutex
}

// NewCarRepository creates a new instance of DefaultCarRepository with initial data.
func NewCarRepository(initialData map[string]c.Car) CarRepository {
	if initialData == nil {
		initialData = make(map[string]c.Car)
	}

	repo := &DefaultCarRepository{
		cars: initialData,
	}
	return repo
}

// Find retrieves a car by its ID.
func (r *DefaultCarRepository) Find(id string) (c.Car, error) {
	r.mu.RLock()
	car, exists := r.cars[id]
	r.mu.RUnlock()

	if !exists {
		return c.Car{}, e.ErrCarNotFound
	}
	return car, nil
}

// List returns all stored cars matching the provided filters.
func (r *DefaultCarRepository) List(f c.CarFilters) (c.Cars, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make(c.Cars, 0, len(r.cars))

	for _, car := range r.cars {
		if f.Make != "" && !strings.EqualFold(car.Make, f.Make) {
			continue
		}
		if f.Model != "" && !strings.EqualFold(car.Model, f.Model) {
			continue
		}
		if f.Year != nil && *f.Year != car.Year {
			continue
		}
		list = append(list, car)
	}

	return list, nil
}

// Create stores a new car in the repository.
func (r *DefaultCarRepository) Create(car *c.Car) error {
	id, err := utils.GenerateID()
	if err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	car.ID = id
	r.cars[car.ID] = *car

	return nil
}

// Update updates an existing car in the repository.
func (r *DefaultCarRepository) Update(car *c.Car) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	existingCar, exists := r.cars[car.ID]
	if !exists {
		return e.ErrCarNotFound
	}

	if car.Package == nil {
		car.Package = existingCar.Package
	}

	if car.Mileage == nil {
		car.Mileage = existingCar.Mileage
	}

	if car.Price == nil {
		car.Price = existingCar.Price
	}

	r.cars[car.ID] = *car
	return nil
}

// PartialUpdate partially updates an existing car in the repository.
func (r *DefaultCarRepository) PartialUpdate(params c.UpdateCarParams) (c.Car, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	storedCar, exists := r.cars[params.ID]
	if !exists {
		return c.Car{}, e.ErrCarNotFound
	}

	updatedCar := storedCar
	if params.Make != nil {
		updatedCar.Make = *params.Make
	}
	if params.Model != nil {
		updatedCar.Model = *params.Model
	}
	if params.Color != nil {
		updatedCar.Color = *params.Color
	}
	if params.Category != nil {
		updatedCar.Category = *params.Category
	}
	if params.Year != nil {
		updatedCar.Year = *params.Year
	}
	if params.Package != nil {
		updatedCar.Package = params.Package
	}
	if params.Mileage != nil {
		updatedCar.Mileage = params.Mileage
	}
	if params.Price != nil {
		updatedCar.Price = params.Price
	}
	r.cars[params.ID] = updatedCar

	return updatedCar, nil
}

// Delete removes a car identified by its ID from the repository.
func (r *DefaultCarRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.cars[id]; !ok {
		return e.ErrCarNotFound
	}

	delete(r.cars, id)
	return nil
}
