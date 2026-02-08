package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Valentin-Makurin/gophkeeper/internal/common"
	gophkeeper "github.com/Valentin-Makurin/gophkeeper/internal/proto/gen"
	"github.com/Valentin-Makurin/gophkeeper/internal/server/config"
	"github.com/Valentin-Makurin/gophkeeper/internal/server/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type PostgresRepository struct {
	db *pgxpool.Pool
}

func New(ctx context.Context, cfg config.Config) (*PostgresRepository, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.SSLMode,
	)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &PostgresRepository{db: pool}, nil
}

func (r *PostgresRepository) CreateUser(ctx context.Context, login string, passwordHash []byte) (string, error) {
	var userID string
	query := `INSERT INTO users (login, password_hash) 
			  VALUES ($1, $2) RETURNING id`

	err := r.db.QueryRow(ctx, query, login, passwordHash).Scan(&userID)
	if err != nil {
		return "", fmt.Errorf("failed to create user: %w", err)
	}

	return userID, nil
}

func (r *PostgresRepository) GetUserByLogin(ctx context.Context, login string) (*repository.User, error) {
	var user repository.User
	query := `SELECT id, 
					 login,
					 password_hash,
					 created_at 
			  FROM users 
			  WHERE login = $1`

	err := r.db.QueryRow(ctx, query, login).Scan(
		&user.ID,
		&user.Login,
		&user.PasswordHash,
		&user.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

func (r *PostgresRepository) GetSecrets(ctx context.Context, userID string) ([]*gophkeeper.EncryptedSecret, error) {
	query := `
        SELECT id,
			   type,
			   encrypted_meta,
			   encrypted_data,
			   version,
			   is_deleted,
			   updated_at
        FROM secrets 
        WHERE user_id = $1 AND NOT is_deleted
        ORDER BY updated_at
    `

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query secrets: %w", err)
	}
	defer rows.Close()

	var secrets []*gophkeeper.EncryptedSecret
	for rows.Next() {
		var secret gophkeeper.EncryptedSecret
		var secretType string
		var updatedAt time.Time

		err := rows.Scan(
			&secret.Id,
			&secretType,
			&secret.EncryptedMeta,
			&secret.EncryptedData,
			&secret.Version,
			&secret.IsDeleted,
			&updatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan secret: %w", err)
		}

		secret.Type = common.DBToProto(common.SecretType(secretType))
		secret.UpdatedAt = timestamppb.New(updatedAt)
		secrets = append(secrets, &secret)
	}

	return secrets, nil
}

func (r *PostgresRepository) GetDeletedSecrets(ctx context.Context, userID string) ([]string, error) {
	query := `
        SELECT id FROM secrets 
        WHERE user_id = $1 
		  AND is_deleted = true
    `

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query deleted secrets: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("failed to scan id: %w", err)
		}
		ids = append(ids, id)
	}

	return ids, nil
}

func (r *PostgresRepository) SaveSecrets(ctx context.Context, userID string, secrets []*gophkeeper.EncryptedSecret) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	for _, secret := range secrets {
		query := `
            INSERT INTO secrets (id, user_id, type, encrypted_meta, encrypted_data, version, is_deleted, updated_at)
            VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
            ON CONFLICT (user_id, id) DO UPDATE SET
                type = EXCLUDED.type,
                encrypted_meta = EXCLUDED.encrypted_meta,
                encrypted_data = EXCLUDED.encrypted_data,
                version = EXCLUDED.version,
                is_deleted = EXCLUDED.is_deleted,
                updated_at = EXCLUDED.updated_at
            WHERE secrets.version < EXCLUDED.version
        `

		dbType := common.ProtoToDB(secret.Type)

		_, err := tx.Exec(ctx, query,
			secret.Id,
			userID,
			dbType,
			secret.EncryptedMeta,
			secret.EncryptedData,
			secret.Version,
			secret.IsDeleted,
			secret.UpdatedAt.AsTime(),
		)

		if err != nil {
			return fmt.Errorf("failed to save secret %s: %w", secret.Id, err)
		}
	}

	return tx.Commit(ctx)
}

func (r *PostgresRepository) Close() error {
	r.db.Close()
	return nil
}

func (r *PostgresRepository) Ping(ctx context.Context) error {
	return r.db.Ping(ctx)
}

func (r *PostgresRepository) GetSecretVersions(ctx context.Context, userID string, secretIDs []string) (map[string]int32, error) {
	if len(secretIDs) == 0 {
		return map[string]int32{}, nil
	}

	query := `
        SELECT id, version 
		FROM secrets 
        WHERE user_id = $1 
		  AND id = ANY($2) 
		  AND NOT is_deleted
    `

	rows, err := r.db.Query(ctx, query, userID, secretIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to query secret versions: %w", err)
	}
	defer rows.Close()

	versions := make(map[string]int32)
	for rows.Next() {
		var id string
		var version int32
		if err := rows.Scan(&id, &version); err != nil {
			return nil, fmt.Errorf("failed to scan version: %w", err)
		}
		versions[id] = version
	}

	return versions, nil
}

func (r *PostgresRepository) GetUserByID(ctx context.Context, id string) (*repository.User, error) {
	var user repository.User
	query := `SELECT id,
					 login,
					 password_hash,
					 created_at 
			  FROM users 
			  WHERE id = $1`

	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Login,
		&user.PasswordHash,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	return &user, nil
}

func (r *PostgresRepository) GetSecretsByIDs(ctx context.Context, userID string, ids []string, filter gophkeeper.DataType) ([]*gophkeeper.EncryptedSecret, error) {

	query := `
        SELECT id,
			   type,
			   encrypted_meta,
			   encrypted_data,
			   version,
			   is_deleted,
			   updated_at
        FROM secrets 
        WHERE user_id = $1 
		AND NOT is_deleted
    `

	args := []any{userID}
	argIdx := 2

	if len(ids) > 0 {
		query += fmt.Sprintf(" AND id = ANY($%d)", argIdx)
		args = append(args, ids)
		argIdx++
	}

	if filter != gophkeeper.DataType_DATA_TYPE_UNSPECIFIED {
		dbType := common.ProtoToDB(filter)
		query += fmt.Sprintf(" AND type = $%d", argIdx)
		args = append(args, dbType)
	}

	query += " ORDER BY updated_at"

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query secrets: %w", err)
	}
	defer rows.Close()

	var secrets []*gophkeeper.EncryptedSecret
	for rows.Next() {
		var secret gophkeeper.EncryptedSecret
		var dbType string
		var updatedAt time.Time

		err := rows.Scan(
			&secret.Id,
			&dbType,
			&secret.EncryptedMeta,
			&secret.EncryptedData,
			&secret.Version,
			&secret.IsDeleted,
			&updatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan secret: %w", err)
		}

		secret.Type = common.DBToProto(common.SecretType(dbType))
		secret.UpdatedAt = timestamppb.New(updatedAt)
		secrets = append(secrets, &secret)
	}

	return secrets, nil
}
