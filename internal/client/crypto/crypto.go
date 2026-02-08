package crypto

import (
	"encoding/json"
	"fmt"

	"github.com/Valentin-Makurin/gophkeeper/internal/client/models"
	pb "github.com/Valentin-Makurin/gophkeeper/internal/proto/gen"
	"golang.org/x/crypto/argon2"
	"google.golang.org/protobuf/types/known/timestamppb"

	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"

	"io"
)

type Crypto struct {
	masterPassword string
	salt           []byte
}

func New(masterPassword string) *Crypto {
	return &Crypto{
		masterPassword: masterPassword,
		salt:           []byte("user-salt"),
	}
}

func (c *Crypto) deriveKey() []byte {
	return argon2.IDKey(
		[]byte(c.masterPassword),
		c.salt,
		1,
		64*1024,
		4,
		32,
	)
}

func (c *Crypto) Encrypt(plaintext []byte) ([]byte, error) {
	key := c.deriveKey()

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)

	return ciphertext, nil
}

func (c *Crypto) Decrypt(data []byte) ([]byte, error) {
	key := c.deriveKey()

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}

func (c *Crypto) LocalSecretToEncrypted(secret *models.LocalSecret) (*pb.EncryptedSecret, error) {
	meta := map[string]string{"title": secret.Title}
	var content map[string]string

	switch secret.Type {
	case "login":
		content = map[string]string{
			"username": secret.Username,
			"password": secret.Password,
		}
		if secret.URL != "" {
			meta["url"] = secret.URL
		}
	case "text":
		content = map[string]string{"content": secret.Content}
	case "card":
		content = map[string]string{
			"number": secret.CardNumber,
			"holder": secret.CardHolder,
			"expiry": secret.CardExpiry,
			"cvv":    secret.CardCVV,
		}
	case "binary":
		content = map[string]string{
			"filename": secret.Filename,
			"size":     fmt.Sprintf("%d", len(secret.Content)),
			"data":     secret.Content,
		}
	default:
		content = map[string]string{}
	}

	metaJSON, _ := json.Marshal(meta)
	contentJSON, _ := json.Marshal(content)

	var pbType pb.DataType
	switch secret.Type {
	case "login":
		pbType = pb.DataType_DATA_TYPE_LOGIN_PASS
	case "text":
		pbType = pb.DataType_DATA_TYPE_TEXT
	case "card":
		pbType = pb.DataType_DATA_TYPE_CARD
	case "binary":
		pbType = pb.DataType_DATA_TYPE_BINARY
	default:
		pbType = pb.DataType_DATA_TYPE_TEXT
	}

	EncryptedMeta, err := c.Encrypt(metaJSON)
	if err != nil {
		return nil, err
	}
	EncryptedData, err := c.Encrypt(contentJSON)
	if err != nil {
		return nil, err
	}

	return &pb.EncryptedSecret{
		Id:            secret.ID,
		Type:          pbType,
		EncryptedMeta: EncryptedMeta,
		EncryptedData: EncryptedData,
		Version:       int32(secret.Version),
		IsDeleted:     false,
		UpdatedAt:     timestamppb.New(secret.UpdatedAt),
	}, nil
}

func (c *Crypto) EncryptedToLocalSecret(encrypted *pb.EncryptedSecret) (*models.LocalSecret, error) {
	metaJSON, err := c.Decrypt(encrypted.EncryptedMeta)
	if err != nil {
		return nil, err
	}

	var meta map[string]string
	if err := json.Unmarshal(metaJSON, &meta); err != nil {
		return nil, err
	}

	contentJSON, err := c.Decrypt(encrypted.EncryptedData)
	if err != nil {
		return nil, err
	}

	var content map[string]string
	if err := json.Unmarshal(contentJSON, &content); err != nil {
		return nil, err
	}

	var secret models.LocalSecret
	secret.ID = encrypted.Id
	secret.Version = int(encrypted.Version)
	secret.UpdatedAt = encrypted.UpdatedAt.AsTime()

	if title, ok := meta["title"]; ok {
		secret.Title = title
	}

	switch encrypted.Type {
	case pb.DataType_DATA_TYPE_LOGIN_PASS:
		secret.Type = "login"
		secret.Username = content["username"]
		secret.Password = content["password"]
		secret.URL = meta["url"]
	case pb.DataType_DATA_TYPE_TEXT:
		secret.Type = "text"
		secret.Content = content["content"]
	case pb.DataType_DATA_TYPE_CARD:
		secret.Type = "card"
		secret.CardNumber = content["number"]
		secret.CardHolder = content["holder"]
		secret.CardExpiry = content["expiry"]
		secret.CardCVV = content["cvv"]
	case pb.DataType_DATA_TYPE_BINARY:
		secret.Type = "binary"
		secret.Filename = content["filename"]
		secret.Content = content["data"]
	default:
		secret.Type = "text"
	}

	return &secret, nil
}
