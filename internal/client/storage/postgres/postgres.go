package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/Valentin-Makurin/gophkeeper/internal/client/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ClientStorage struct {
	db *pgxpool.Pool
}

func New(ctx context.Context, dsn string) (*ClientStorage, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &ClientStorage{db: pool}, nil
}

func (s *ClientStorage) UpsertSecret(ctx context.Context, secret *models.LocalSecret) error {
	metadata := map[string]string{"title": secret.Title, "url": secret.URL}
	metadataJSON, _ := json.Marshal(metadata)

	query := `
        INSERT INTO local_secrets 
        (id, type, title, username, password, url, content, 
         card_number, card_holder, card_expiry, card_cvv, filename,
         metadata, version, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
        ON CONFLICT (id) DO UPDATE SET
            type = EXCLUDED.type,
            title = EXCLUDED.title,
            username = EXCLUDED.username,
            password = EXCLUDED.password,
            url = EXCLUDED.url,
            content = EXCLUDED.content,
            card_number = EXCLUDED.card_number,
            card_holder = EXCLUDED.card_holder,
            card_expiry = EXCLUDED.card_expiry,
            card_cvv = EXCLUDED.card_cvv,
            filename = EXCLUDED.filename,
            metadata = EXCLUDED.metadata,
            version = EXCLUDED.version,
            updated_at = EXCLUDED.updated_at,
            is_deleted = FALSE
    `

	_, err := s.db.Exec(ctx, query,
		secret.ID,
		secret.Type,
		secret.Title,
		secret.Username,
		secret.Password,
		secret.URL,
		secret.Content,
		secret.CardNumber,
		secret.CardHolder,
		secret.CardExpiry,
		secret.CardCVV,
		secret.Filename,
		metadataJSON,
		secret.Version,
		secret.UpdatedAt,
	)

	return err
}

func (s *ClientStorage) GetAllSecrets(ctx context.Context) ([]*models.LocalSecret, error) {
	query := `
        SELECT  id,
				type,
				title,
				username,
				password,
				url,
				content,
                card_number,
				card_holder,
				card_expiry,
				card_cvv,
				filename,
                version,
				updated_at
        FROM local_secrets
        WHERE NOT is_deleted
        ORDER BY updated_at DESC
    `

	rows, err := s.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var secrets []*models.LocalSecret
	for rows.Next() {
		var secret models.LocalSecret
		var url, content, cardNumber, cardHolder, cardExpiry, cardCVV, filename sql.NullString

		err := rows.Scan(
			&secret.ID,
			&secret.Type,
			&secret.Title,
			&secret.Username,
			&secret.Password,
			&url,
			&content,
			&cardNumber,
			&cardHolder,
			&cardExpiry,
			&cardCVV,
			&filename,
			&secret.Version,
			&secret.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		if url.Valid {
			secret.URL = url.String
		}
		if content.Valid {
			secret.Content = content.String
		}
		if cardNumber.Valid {
			secret.CardNumber = cardNumber.String
		}
		if cardHolder.Valid {
			secret.CardHolder = cardHolder.String
		}
		if cardExpiry.Valid {
			secret.CardExpiry = cardExpiry.String
		}
		if cardCVV.Valid {
			secret.CardCVV = cardCVV.String
		}
		if filename.Valid {
			secret.Filename = filename.String
		}

		secrets = append(secrets, &secret)
	}

	return secrets, nil
}

func (s *ClientStorage) GetSecretByID(ctx context.Context, id string) (*models.LocalSecret, error) {
	query := `
        SELECT  id,
		 		type,
				title,
				username,
				password,
				url,
				content,
                card_number,
				card_holder,
				card_expiry,
				card_cvv,
				filename,
                version,
				updated_at
        FROM local_secrets
        WHERE id = $1 
		  AND NOT is_deleted
    `

	var secret models.LocalSecret
	var url, content, cardNumber, cardHolder, cardExpiry, cardCVV, filename sql.NullString

	err := s.db.QueryRow(ctx, query, id).Scan(
		&secret.ID,
		&secret.Type,
		&secret.Title,
		&secret.Username,
		&secret.Password,
		&url,
		&content,
		&cardNumber,
		&cardHolder,
		&cardExpiry,
		&cardCVV,
		&filename,
		&secret.Version,
		&secret.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	if url.Valid {
		secret.URL = url.String
	}
	if content.Valid {
		secret.Content = content.String
	}
	if cardNumber.Valid {
		secret.CardNumber = cardNumber.String
	}
	if cardHolder.Valid {
		secret.CardHolder = cardHolder.String
	}
	if cardExpiry.Valid {
		secret.CardExpiry = cardExpiry.String
	}
	if cardCVV.Valid {
		secret.CardCVV = cardCVV.String
	}
	if filename.Valid {
		secret.Filename = filename.String
	}

	return &secret, nil
}

func (s *ClientStorage) DeleteSecret(ctx context.Context, id string) error {
	query := `UPDATE local_secrets 
			     SET is_deleted = TRUE, updated_at = NOW() 
				 WHERE id = $1`
	_, err := s.db.Exec(ctx, query, id)
	return err
}

func (s *ClientStorage) Close() error {
	s.db.Close()
	return nil
}
