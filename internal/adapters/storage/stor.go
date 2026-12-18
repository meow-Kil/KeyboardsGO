package storage

import (
	"context"
	"database/sql"
	"log"
	"strings"
	"time"

	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"

	"github.com/meow-Kil/KeyboardsGO/internal/core/domain"
)

type PostgresStorage struct {
	db *sql.DB
}

func NewPostgresStorage(ctx context.Context, dsn string) (*PostgresStorage, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	log.Println("Connected to PostgreSQL database")

	if err := createTable(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	log.Println("Table 'keyboards' created or already exists")

	if err := createUsersTable(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	log.Println("Table 'users' created or already exists")

	if err := createKeycapTypesTable(ctx, db); err != nil {
		db.Close()
		return nil, err
	}

	if err := migratePasswords(ctx, db); err != nil {
		db.Close()
		return nil, err
	}

	return &PostgresStorage{db: db}, nil
}

func createTable(ctx context.Context, db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS keyboards (
		id SERIAL PRIMARY KEY,
		keycap_type VARCHAR(100) NOT NULL,
		base_type VARCHAR(100) NOT NULL,
		switch_type VARCHAR(100) NOT NULL,
		color VARCHAR(50) NOT NULL
	)`
	_, err := db.ExecContext(ctx, query)
	if err != nil {
		log.Printf("Error creating table: %v", err)
	}
	return err
}

func createUsersTable(ctx context.Context, db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		login VARCHAR(100) NOT NULL UNIQUE,
		password VARCHAR(100) NOT NULL,
		is_admin BOOLEAN DEFAULT FALSE
	)`
	_, err := db.ExecContext(ctx, query)
	return err
}

func createKeycapTypesTable(ctx context.Context, db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS keycap_types (
		id SERIAL PRIMARY KEY,
		name VARCHAR(100) NOT NULL UNIQUE
	)`
	_, err := db.ExecContext(ctx, query)
	return err
}

// migratePasswords перехэширует plaintext-пароли, оставшиеся от старой версии.
func migratePasswords(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, `SELECT id, password FROM users`)
	if err != nil {
		return err
	}

	type entry struct {
		id uint
		pw string
	}
	var toMigrate []entry

	for rows.Next() {
		var e entry
		if err := rows.Scan(&e.id, &e.pw); err != nil {
			log.Printf("migratePasswords scan: %v", err)
			continue
		}
		if !isBcryptHash(e.pw) {
			toMigrate = append(toMigrate, e)
		}
	}
	rows.Close()

	for _, e := range toMigrate {
		hash, err := bcrypt.GenerateFromPassword([]byte(e.pw), bcrypt.DefaultCost)
		if err != nil {
			log.Printf("migratePasswords hash id=%d: %v", e.id, err)
			continue
		}
		if _, err := db.ExecContext(ctx, `UPDATE users SET password = $1 WHERE id = $2`, string(hash), e.id); err != nil {
			log.Printf("migratePasswords update id=%d: %v", e.id, err)
			continue
		}
		log.Printf("migratePasswords: password for user id=%d hashed", e.id)
	}
	return nil
}

func isBcryptHash(s string) bool {
	return strings.HasPrefix(s, "$2a$") ||
		strings.HasPrefix(s, "$2b$") ||
		strings.HasPrefix(s, "$2y$")
}

func (s *PostgresStorage) Close() {
	if s.db != nil {
		s.db.Close()
	}
}

// ----- keyboards -----

func (s *PostgresStorage) Add(ctx context.Context, k domain.Keyboard) domain.Keyboard {
	query := `
	INSERT INTO keyboards (keycap_type, base_type, switch_type, color) 
	VALUES ($1, $2, $3, $4) 
	RETURNING id`

	var id uint
	err := s.db.QueryRowContext(ctx, query, k.KeycapType, k.BaseType, k.SwitchType, k.Color).Scan(&id)
	if err != nil {
		log.Printf("Error adding keyboard: %v", err)
		return k
	}

	k.Id = id
	return k
}

func (s *PostgresStorage) Get(ctx context.Context) []domain.Keyboard {
	rows, err := s.db.QueryContext(ctx, `SELECT id, keycap_type, base_type, switch_type, color FROM keyboards ORDER BY id`)
	if err != nil {
		log.Printf("Error getting keyboards: %v", err)
		return []domain.Keyboard{}
	}
	defer rows.Close()

	keyboards := []domain.Keyboard{}
	for rows.Next() {
		var k domain.Keyboard
		if err := rows.Scan(&k.Id, &k.KeycapType, &k.BaseType, &k.SwitchType, &k.Color); err != nil {
			log.Printf("Error scanning keyboard: %v", err)
			continue
		}
		keyboards = append(keyboards, k)
	}
	return keyboards
}

func (s *PostgresStorage) GetById(ctx context.Context, id uint) *domain.Keyboard {
	query := `SELECT id, keycap_type, base_type, switch_type, color FROM keyboards WHERE id = $1`
	row := s.db.QueryRowContext(ctx, query, id)

	var k domain.Keyboard
	err := row.Scan(&k.Id, &k.KeycapType, &k.BaseType, &k.SwitchType, &k.Color)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		log.Printf("Error getting keyboard by id: %v", err)
		return nil
	}

	return &k
}

func (s *PostgresStorage) Remove(ctx context.Context, id uint) {
	query := `DELETE FROM keyboards WHERE id = $1`
	_, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		log.Printf("Error removing keyboard: %v", err)
	}
}

func (s *PostgresStorage) Update(ctx context.Context, id uint, keyboard domain.Keyboard) *domain.Keyboard {
	query := `
	UPDATE keyboards 
	SET keycap_type = $1, base_type = $2, switch_type = $3, color = $4 
	WHERE id = $5 
	RETURNING id, keycap_type, base_type, switch_type, color`

	var updatedKeyboard domain.Keyboard
	err := s.db.QueryRowContext(ctx, query,
		keyboard.KeycapType,
		keyboard.BaseType,
		keyboard.SwitchType,
		keyboard.Color,
		id,
	).Scan(
		&updatedKeyboard.Id,
		&updatedKeyboard.KeycapType,
		&updatedKeyboard.BaseType,
		&updatedKeyboard.SwitchType,
		&updatedKeyboard.Color,
	)

	if err != nil {
		log.Printf("Error updating keyboard: %v", err)
		return nil
	}

	return &updatedKeyboard
}

// ----- users -----

// AddUser принимает уже готовый bcrypt-хэш. Хэширование — обязанность UserService.
func (s *PostgresStorage) AddUser(ctx context.Context, login, passwordHash string, isAdmin bool) (*domain.User, error) {
	query := `INSERT INTO users (login, password, is_admin) VALUES ($1, $2, $3) RETURNING id`
	var id uint
	err := s.db.QueryRowContext(ctx, query, login, passwordHash, isAdmin).Scan(&id)
	if err != nil {
		return nil, err
	}
	return &domain.User{ID: id, Login: login, PasswordHash: passwordHash, IsAdmin: isAdmin}, nil
}

func (s *PostgresStorage) GetUserByLogin(ctx context.Context, login string) (*domain.User, error) {
	query := `SELECT id, login, password, is_admin FROM users WHERE login = $1`
	row := s.db.QueryRowContext(ctx, query, login)
	var user domain.User
	err := row.Scan(&user.ID, &user.Login, &user.PasswordHash, &user.IsAdmin)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// ----- keycap_types -----

func (s *PostgresStorage) AddKeycapType(ctx context.Context, kt domain.KeycapType) domain.KeycapType {
	query := `INSERT INTO keycap_types (name) VALUES ($1) RETURNING id`
	var id uint
	err := s.db.QueryRowContext(ctx, query, kt.Name).Scan(&id)
	if err != nil {
		log.Printf("Error adding keycap type: %v", err)
		return kt
	}
	kt.ID = id
	return kt
}

func (s *PostgresStorage) GetKeycapTypes(ctx context.Context) []domain.KeycapType {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name FROM keycap_types ORDER BY id`)
	if err != nil {
		log.Printf("Error getting keycap types: %v", err)
		return []domain.KeycapType{}
	}
	defer rows.Close()

	types := []domain.KeycapType{}
	for rows.Next() {
		var kt domain.KeycapType
		if err := rows.Scan(&kt.ID, &kt.Name); err != nil {
			log.Printf("Error scanning keycap type: %v", err)
			continue
		}
		types = append(types, kt)
	}
	return types
}

func (s *PostgresStorage) GetKeycapTypeByID(ctx context.Context, id uint) *domain.KeycapType {
	var kt domain.KeycapType
	err := s.db.QueryRowContext(ctx, `SELECT id, name FROM keycap_types WHERE id = $1`, id).
		Scan(&kt.ID, &kt.Name)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		log.Printf("Error getting keycap type by id: %v", err)
		return nil
	}
	return &kt
}

func (s *PostgresStorage) UpdateKeycapType(ctx context.Context, id uint, kt domain.KeycapType) *domain.KeycapType {
	query := `UPDATE keycap_types SET name = $1 WHERE id = $2 RETURNING id, name`
	var updated domain.KeycapType
	err := s.db.QueryRowContext(ctx, query, kt.Name, id).Scan(&updated.ID, &updated.Name)
	if err != nil {
		log.Printf("Error updating keycap type: %v", err)
		return nil
	}
	return &updated
}

func (s *PostgresStorage) DeleteKeycapType(ctx context.Context, id uint) {
	_, err := s.db.ExecContext(ctx, `DELETE FROM keycap_types WHERE id = $1`, id)
	if err != nil {
		log.Printf("Error deleting keycap type: %v", err)
	}
}