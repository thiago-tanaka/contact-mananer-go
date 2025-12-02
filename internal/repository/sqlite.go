package repository

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	"contact-manager/internal/model"
	"contact-manager/internal/util"

	_ "github.com/mattn/go-sqlite3"
)

// SQLiteRepository implements Repository using SQLite.
type SQLiteRepository struct {
	db   *sql.DB
	path string
}

var _ Repository = (*SQLiteRepository)(nil)

const DefaultDBPath = "data/contacts.db"

// NewSQLite creates a new SQLite repository.
func NewSQLite(path string) (*SQLiteRepository, error) {
	if path == "" {
		path = getDefaultPath()
	}

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	repo := &SQLiteRepository{
		db:   db,
		path: path,
	}

	if err := repo.createTable(); err != nil {
		db.Close()
		return nil, err
	}

	return repo, nil
}

func getDefaultPath() string {
	if path := os.Getenv("CONTACT_DB_PATH"); path != "" {
		return path
	}
	return DefaultDBPath
}

func (r *SQLiteRepository) createTable() error {
	query := `
		CREATE TABLE IF NOT EXISTS contacts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			first_name TEXT NOT NULL,
			last_name TEXT NOT NULL,
			email TEXT,
			phone TEXT,
			address TEXT,
			notes TEXT,
			is_favorite INTEGER DEFAULT 0,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		);
	`
	_, err := r.db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}
	return nil
}

func (r *SQLiteRepository) Save(c *model.Contact) error {
	query := `
		INSERT INTO contacts (first_name, last_name, email, phone, address, notes, is_favorite, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);
	`

	now := time.Now()
	c.CreatedAt = now
	c.UpdatedAt = now

	result, err := r.db.Exec(query,
		c.FirstName,
		c.LastName,
		c.Email,
		c.Phone,
		c.Address,
		c.Notes,
		util.BoolToInt(c.IsFavorite),
		c.CreatedAt.Unix(),
		c.UpdatedAt.Unix(),
	)
	if err != nil {
		return fmt.Errorf("failed to insert contact: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	c.ID = int(id)
	return nil
}

func (r *SQLiteRepository) Update(c *model.Contact) error {
	query := `
		UPDATE contacts
		SET first_name=?, last_name=?, email=?, phone=?, address=?, notes=?, is_favorite=?, updated_at=?
		WHERE id=?;
	`

	c.UpdatedAt = time.Now()

	result, err := r.db.Exec(query,
		c.FirstName,
		c.LastName,
		c.Email,
		c.Phone,
		c.Address,
		c.Notes,
		util.BoolToInt(c.IsFavorite),
		c.UpdatedAt.Unix(),
		c.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update contact: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *SQLiteRepository) FindByID(id int) (*model.Contact, error) {
	query := `
		SELECT id, first_name, last_name, email, phone, address, notes, is_favorite, created_at, updated_at
		FROM contacts WHERE id = ?;
	`

	row := r.db.QueryRow(query, id)
	return scanContact(row)
}

func (r *SQLiteRepository) FindAll() ([]*model.Contact, error) {
	query := `
		SELECT id, first_name, last_name, email, phone, address, notes, is_favorite, created_at, updated_at
		FROM contacts ORDER BY id;
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query contacts: %w", err)
	}
	defer rows.Close()

	return scanContacts(rows)
}

func (r *SQLiteRepository) Search(query string) ([]*model.Contact, error) {
	sqlQuery := `
		SELECT id, first_name, last_name, email, phone, address, notes, is_favorite, created_at, updated_at
		FROM contacts WHERE
		first_name LIKE ? COLLATE NOCASE OR
		last_name LIKE ? COLLATE NOCASE OR
		email LIKE ? COLLATE NOCASE OR
		phone LIKE ? COLLATE NOCASE OR
		address LIKE ? COLLATE NOCASE OR
		notes LIKE ? COLLATE NOCASE;
	`

	pattern := "%" + query + "%"
	rows, err := r.db.Query(sqlQuery, pattern, pattern, pattern, pattern, pattern, pattern)
	if err != nil {
		return nil, fmt.Errorf("failed to search contacts: %w", err)
	}
	defer rows.Close()

	return scanContacts(rows)
}

func (r *SQLiteRepository) FindFavorites() ([]*model.Contact, error) {
	query := `
		SELECT id, first_name, last_name, email, phone, address, notes, is_favorite, created_at, updated_at
		FROM contacts WHERE is_favorite = 1;
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query favorites: %w", err)
	}
	defer rows.Close()

	return scanContacts(rows)
}

func (r *SQLiteRepository) Delete(id int) error {
	result, err := r.db.Exec("DELETE FROM contacts WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete contact: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *SQLiteRepository) Count() (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM contacts").Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count contacts: %w", err)
	}
	return count, nil
}

func (r *SQLiteRepository) Exists(id int) (bool, error) {
	var exists int
	err := r.db.QueryRow("SELECT 1 FROM contacts WHERE id = ?", id).Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to check existence: %w", err)
	}
	return true, nil
}

func (r *SQLiteRepository) Close() error {
	return r.db.Close()
}

// --- Helper Functions ---

func scanContact(row *sql.Row) (*model.Contact, error) {
	var c model.Contact
	var isFavorite int
	var createdAt, updatedAt int64

	err := row.Scan(
		&c.ID,
		&c.FirstName,
		&c.LastName,
		&c.Email,
		&c.Phone,
		&c.Address,
		&c.Notes,
		&isFavorite,
		&createdAt,
		&updatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan contact: %w", err)
	}

	c.IsFavorite = isFavorite != 0
	c.CreatedAt = time.Unix(createdAt, 0)
	c.UpdatedAt = time.Unix(updatedAt, 0)

	return &c, nil
}

func scanContacts(rows *sql.Rows) ([]*model.Contact, error) {
	var contacts []*model.Contact

	for rows.Next() {
		var c model.Contact
		var isFavorite int
		var createdAt, updatedAt int64

		err := rows.Scan(
			&c.ID,
			&c.FirstName,
			&c.LastName,
			&c.Email,
			&c.Phone,
			&c.Address,
			&c.Notes,
			&isFavorite,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan contact: %w", err)
		}

		c.IsFavorite = isFavorite != 0
		c.CreatedAt = time.Unix(createdAt, 0)
		c.UpdatedAt = time.Unix(updatedAt, 0)

		contacts = append(contacts, &c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return contacts, nil
}
