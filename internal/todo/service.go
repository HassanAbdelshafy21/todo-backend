package todo

import (
	"errors"
	"strings"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetAll() ([]Todo, error) {
	return s.repo.GetAll()
}

func (s *Service) GetByID(id int) (*Todo, error) {
	if id <= 0 {
		return nil, errors.New("invalid todo ID")
	}
	return s.repo.GetByID(id)
}

func (s *Service) CreateTodo(title, description string) (*Todo, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, errors.New("title is required")
	}

	todo := &Todo{
		Title:       title,
		Description: strings.TrimSpace(description),
		Completed:   false,
	}

	err := s.repo.Create(todo)
	if err != nil {
		return nil, err
	}

	return todo, nil
}

func (s *Service) UpdateTodo(id int, title, description string, completed *bool) (*Todo, error) {
	if id <= 0 {
		return nil, errors.New("invalid todo ID")
	}

	todo, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if todo == nil {
		return nil, errors.New("todo not found")
	}

	if title != "" {
		todo.Title = strings.TrimSpace(title)
	}
	if description != "" {
		todo.Description = strings.TrimSpace(description)
	}
	if completed != nil {
		todo.Completed = *completed
	}

	err = s.repo.Update(todo)
	if err != nil {
		return nil, err
	}

	return todo, nil
}

func (s *Service) ToggleComplete(id int) error {
	if id <= 0 {
		return errors.New("invalid todo ID")
	}

	todo, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if todo == nil {
		return errors.New("todo not found")
	}

	todo.Completed = !todo.Completed
	return s.repo.Update(todo)
}

func (s *Service) DeleteTodo(id int) error {
	if id <= 0 {
		return errors.New("invalid todo ID")
	}

	todo, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if todo == nil {
		return errors.New("todo not found")
	}

	return s.repo.Delete(id)
}