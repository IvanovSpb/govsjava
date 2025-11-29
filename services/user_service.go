package services

import (
	"errors"
	"sync"

	"go-microservice/models"
)

type UserService interface {
	GetAll() []models.User
	GetByID(id int) (models.User, error)
	Create(u models.User) models.User
	Update(id int, u models.User) (models.User, error)
	Delete(id int) error
}

type InMemoryUserService struct {
	mu     sync.RWMutex
	lastID int
	users  map[int]models.User
}

func NewInMemoryUserService() *InMemoryUserService {
	return &InMemoryUserService{
		users: make(map[int]models.User),
	}
}

func (s *InMemoryUserService) GetAll() []models.User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]models.User, 0, len(s.users))
	for _, u := range s.users {
		result = append(result, u)
	}
	return result
}

func (s *InMemoryUserService) GetByID(id int) (models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.users[id]
	if !ok {
		return models.User{}, errors.New("user not found")
	}
	return u, nil
}

func (s *InMemoryUserService) Create(u models.User) models.User {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.lastID++
	u.ID = s.lastID
	s.users[u.ID] = u
	return u
}

func (s *InMemoryUserService) Update(id int, u models.User) (models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.users[id]
	if !ok {
		return models.User{}, errors.New("user not found")
	}
	u.ID = id
	s.users[id] = u
	return u, nil
}

func (s *InMemoryUserService) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[id]; !ok {
		return errors.New("user not found")
	}
	delete(s.users, id)
	return nil
}