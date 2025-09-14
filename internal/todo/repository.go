package todo

type Repository interface {
	GetAll() ([]Todo, error)
	GetByID(id int) (*Todo, error)
	Create(todo *Todo) error
	Update(todo *Todo) error
	Delete(id int) error
}