package todo

type TodoService struct {
	repo TodoRepository
}

func NewTodoService(repo TodoRepository) *TodoService {
	return &TodoService{repo: repo}
}

func (s *TodoService) CreateTodo(todo *Todo) error {
	return s.repo.CreateTodo(todo)
}

func (s *TodoService) UpdateTodo(todo *Todo) error {
	return s.repo.UpdateTodo(todo)
}

func (s *TodoService) DeleteTodo(id uint) error {
	return s.repo.DeleteTodo(id)
}

func (s *TodoService) GetAllTodo() ([]Todo, error) {
	return s.repo.GetAllTodo()
}
