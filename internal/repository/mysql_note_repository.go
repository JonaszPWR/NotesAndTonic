package repository

import (
	"NotesAndTonic/internal/models"
	"database/sql"
)

type MySQLNoteRepository struct {
	db *sql.DB
}

func NewMySQLNoteRepository(db *sql.DB) *MySQLNoteRepository {
	return &MySQLNoteRepository{
		db: db,
	}
}

func (r *MySQLNoteRepository) List() ([]models.Note, error) {

	rows, err := r.db.Query(`
		SELECT id, title, content, created_at, updated_at
		FROM notes
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []models.Note

	for rows.Next() {
		var note models.Note

		err := rows.Scan(
			&note.ID,
			&note.Title,
			&note.Content,
			&note.CreatedAt,
			&note.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		notes = append(notes, note)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return notes, nil
}

func (r *MySQLNoteRepository) Create(note models.Note) (models.Note, error) {

	result, err := r.db.Exec(
		`
		INSERT INTO notes (
			title,
			content,
			created_at,
			updated_at
		)
		VALUES (?, ?, ?, ?)
		`,
		note.Title,
		note.Content,
		note.CreatedAt,
		note.UpdatedAt,
	)

	if err != nil {
		return models.Note{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return models.Note{}, err
	}

	note.ID = int(id)

	return note, nil
}

func (r *MySQLNoteRepository) GetByID(id int) (models.Note, error) {

	var note models.Note

	err := r.db.QueryRow(
		`
		SELECT
			id,
			title,
			content,
			created_at,
			updated_at
		FROM notes
		WHERE id = ?
		`,
		id,
	).Scan(
		&note.ID,
		&note.Title,
		&note.Content,
		&note.CreatedAt,
		&note.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return models.Note{}, models.ErrNoteNotFound
	}

	if err != nil {
		return models.Note{}, err
	}

	return note, nil
}

func (r *MySQLNoteRepository) Update(note models.Note) error {

	result, err := r.db.Exec(
		`
		UPDATE notes
		SET
			title = ?,
			content = ?,
			updated_at = ?
		WHERE id = ?
		`,
		note.Title,
		note.Content,
		note.UpdatedAt,
		note.ID,
	)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return models.ErrNoteNotFound
	}

	return nil
}

func (r *MySQLNoteRepository) Delete(id int) error {

	result, err := r.db.Exec(
		`
		DELETE FROM notes
		WHERE id = ?
		`,
		id,
	)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return models.ErrNoteNotFound
	}

	return nil
}
