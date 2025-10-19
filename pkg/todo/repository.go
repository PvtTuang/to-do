package todo

import (
	"database/sql"
)

type TodoRepository interface {
	CreateTodo(todo *Todo) error
	UpdateTodo(todo *Todo) error
	DeleteTodo(id uint) error
	GetAllTodo() ([]Todo, error)
}

type todoRepository struct {
	db *sql.DB
}

func NewTodoRepository(db *sql.DB) TodoRepository {
	return &todoRepository{db: db}
}

func (r *todoRepository) CreateTodo(todo *Todo) error {
	const insertSql = `
	INSERT INTO todos (name, title, checktodo)
	VALUES ($1, $2, $3)
	RETURNING id, name, title, checktodo, created_at, updated_at;
	`

	return r.db.QueryRow(
		insertSql,
		todo.Name,
		todo.Description,
		todo.Checktodo,
	).Scan(&todo.ID, &todo.Name, &todo.Description, &todo.Checktodo, &todo.CreatedAt, &todo.UpdatedAt)
}

func (r *todoRepository) UpdateTodo(todo *Todo) error {
	const updateSql = `
	UPDATE todos
	SET name = $1, title = $2, checktodo = $3, updated_at = CURRENT_TIMESTAMP
	WHERE id = $4;
	`

	_, err := r.db.Exec(
		updateSql,
		todo.Name,
		todo.Description,
		todo.Checktodo,
		todo.ID,
	)
	return err
}

func (r *todoRepository) DeleteTodo(id uint) error {
	const deleteSql = `DELETE FROM todos WHERE id = $1;`
	_, err := r.db.Exec(deleteSql, id)
	return err
}

func (r *todoRepository) GetAllTodo() ([]Todo, error) {
	const getallSql = `
	SELECT id, name, title, checktodo, created_at, updated_at
	FROM todos
	ORDER BY id;
	`

	rows, err := r.db.Query(getallSql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todos []Todo
	for rows.Next() {
		var t Todo
		err := rows.Scan(&t.ID, &t.Name, &t.Description, &t.Checktodo, &t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			return nil, err
		}
		todos = append(todos, t)
	}

	return todos, nil
}
