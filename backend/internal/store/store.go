package store

import (
	"sync"
	"github.com/Edx0n/reading-club-app/internal/models"
)

type Store struct {
	mu    sync.RWMutex
	books map[string]models.Book
}

func New() *Store {
	return &Store{
		books: map[string]models.Book{
			"1": {ID: "1", Title: "The Great Gatsby", Author: "F. Scott Fitzgerald", Status: "Reading"},
			"2": {ID: "2", Title: "1984", Author: "George Orwell", Status: "Finished"},
		},
	}
}

func (s *Store) List() []models.Book {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]models.Book, 0, len(s.books))
	for _, b := range s.books { list = append(list, b) }
	return list
}

func (s *Store) Get(id string) (models.Book, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.books[id]
	return b, ok
}

func (s *Store) Save(b models.Book) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.books[b.ID] = b
}

func (s *Store) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.books, id)
}