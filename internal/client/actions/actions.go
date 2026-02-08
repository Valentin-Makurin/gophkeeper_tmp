package actions

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Valentin-Makurin/gophkeeper/internal/client/auth"
	"github.com/Valentin-Makurin/gophkeeper/internal/client/config"
	"github.com/Valentin-Makurin/gophkeeper/internal/client/crypto"
	"github.com/Valentin-Makurin/gophkeeper/internal/client/models"
	storagePkg "github.com/Valentin-Makurin/gophkeeper/internal/client/storage"
	"github.com/Valentin-Makurin/gophkeeper/internal/client/utils"
	pb "github.com/Valentin-Makurin/gophkeeper/internal/proto/gen"
	"github.com/google/uuid"
	"github.com/urfave/cli/v2"
	"google.golang.org/grpc/metadata"
)

func Register(c *cli.Context, cfg *config.Config) error {
	conn, err := utils.NewProtoConn(cfg.Server.Address)
	if err != nil {
		return err
	}
	defer conn.Close()

	client := pb.NewAuthServiceClient(conn)

	fmt.Print("Enter login: ")
	var login string
	fmt.Scanln(&login)

	fmt.Print("Enter password: ")
	var password string
	fmt.Scanln(&password)

	hash := auth.GenerateConsistentHash(password)

	resp, err := client.Register(context.Background(), &pb.RegisterRequest{
		Login:        login,
		PasswordHash: hash,
	})

	if err != nil {
		return fmt.Errorf("registration failed: %v", err)
	}

	fmt.Printf("user registered with ID: %s\n", resp.UserId)
	return nil
}

func Login(c *cli.Context, cfg *config.Config) error {
	conn, err := utils.NewProtoConn(cfg.Server.Address)
	if err != nil {
		return err
	}
	defer conn.Close()

	client := pb.NewAuthServiceClient(conn)

	fmt.Print("Enter login: ")
	var login string
	fmt.Scanln(&login)

	fmt.Print("Enter password: ")
	var password string
	fmt.Scanln(&password)

	hash := auth.GenerateConsistentHash(password)
	resp, err := client.Login(context.Background(), &pb.LoginRequest{
		Login:        login,
		PasswordHash: hash,
	})

	if err != nil {
		return fmt.Errorf("login failed: %v", err)
	}

	if err := auth.SaveToken(cfg.TokenFile, resp.Token, resp.UserId, resp.ExpiresAt.AsTime()); err != nil {
		return fmt.Errorf("failed to save token: %v", err)
	}

	fmt.Println(" Login successful!")
	fmt.Printf(" User ID: %s\n", resp.UserId)
	return nil
}

func Logout(c *cli.Context, cfg *config.Config) error {
	if err := auth.DeleteToken(cfg.TokenFile); err != nil {
		if os.IsNotExist(err) {
			fmt.Println("No active session")
			return nil
		}
		return err
	}
	fmt.Println("Logged out")
	return nil
}

func AddLogin(c *cli.Context, cfg *config.Config, dbStorage storagePkg.Storage, crypt *crypto.Crypto) error {
	secret := models.NewLoginSecret(
		uuid.New().String(),
		c.String("title"),
		c.String("username"),
		c.String("password"),
		c.String("url"),
	)

	if err := dbStorage.UpsertSecret(context.Background(), secret); err != nil {
		return fmt.Errorf("failed to save locally: %v", err)
	}

	fmt.Printf("login saved locally with ID: %s\n", secret.ID)

	if token, _ := auth.LoadToken(cfg.TokenFile); token != nil {
		if err := uploadToServer(secret, cfg, crypt); err != nil {
			fmt.Printf("Failed to sync with server: %v\n", err)
		} else {
			fmt.Println("Synced with server")
		}
	}

	return nil
}

func AddText(c *cli.Context, cfg *config.Config, dbStorage storagePkg.Storage, crypt *crypto.Crypto) error {
	secret := models.NewTextSecret(
		uuid.New().String(),
		c.String("title"),
		c.String("content"),
	)

	if err := dbStorage.UpsertSecret(context.Background(), secret); err != nil {
		return fmt.Errorf("failed to save locally: %v", err)
	}

	fmt.Printf("Text secret saved locally with ID: %s\n", secret.ID)

	if token, _ := auth.LoadToken(cfg.TokenFile); token != nil {
		if err := uploadToServer(secret, cfg, crypt); err != nil {
			fmt.Printf("Failed to sync with server: %v\n", err)
		}
	}

	return nil
}

func AddCard(c *cli.Context, cfg *config.Config, dbStorage storagePkg.Storage, crypt *crypto.Crypto) error {
	secret := models.NewCardSecret(
		uuid.New().String(),
		c.String("title"),
		c.String("number"),
		c.String("holder"),
		c.String("expiry"),
		c.String("cvv"),
	)

	if err := dbStorage.UpsertSecret(context.Background(), secret); err != nil {
		return fmt.Errorf("failed to save locally: %v", err)
	}

	fmt.Printf("Card saved locally with ID: %s\n", secret.ID)

	if token, _ := auth.LoadToken(cfg.TokenFile); token != nil {
		if err := uploadToServer(secret, cfg, crypt); err != nil {
			fmt.Printf("Failed to sync with server: %v\n", err)
		}
	}

	return nil
}

func ListSecrets(c *cli.Context, dbStorage storagePkg.Storage) error {
	secrets, err := dbStorage.GetAllSecrets(context.Background())
	if err != nil {
		return fmt.Errorf("failed to list secrets: %v", err)
	}

	if len(secrets) == 0 {
		fmt.Println("No secrets found")
		return nil
	}

	fmt.Printf("Found %d secret(s):\n", len(secrets))
	for i, secret := range secrets {
		fmt.Printf("\n%d. [%s] %s\n", i+1, strings.ToUpper(secret.Type), secret.Title)
		fmt.Printf("   ID: %s\n", secret.ID)
		fmt.Printf("   Updated: %s\n", secret.UpdatedAt.Format("2006-01-02 15:04"))

		switch secret.Type {
		case "login":
			fmt.Printf("   Username: %s\n", secret.Username)
			if secret.URL != "" {
				fmt.Printf("   URL: %s\n", secret.URL)
			}
		case "text":
			if len(secret.Content) > 50 {
				fmt.Printf("   Content: %s...\n", secret.Content[:50])
			} else {
				fmt.Printf("   Content: %s\n", secret.Content)
			}
		case "card":
			masked := secret.CardNumber
			if len(masked) > 4 {
				masked = "****" + masked[len(masked)-4:]
			}
			fmt.Printf("   Card: %s (%s)\n", masked, secret.CardHolder)

		case "binary":
			fmt.Printf("   File: %s\n", secret.Filename)
		}
	}

	return nil
}

func Sync(c *cli.Context, cfg *config.Config, dbStorage storagePkg.Storage, crypt *crypto.Crypto) error {
	tokenInfo, err := auth.LoadToken(cfg.TokenFile)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("not logged in. Please run 'gophkeeper login' first")
		}
		return fmt.Errorf("failed to load token: %v", err)
	}

	if err := fullSync(tokenInfo, cfg, dbStorage, crypt); err != nil {
		return fmt.Errorf("sync failed: %v", err)
	}

	fmt.Println("Sync completed successfully")
	return nil
}

func uploadToServer(secret *models.LocalSecret, cfg *config.Config, crypt *crypto.Crypto) error {
	tokenInfo, err := auth.LoadToken(cfg.TokenFile)
	if err != nil {
		return nil
	}

	conn, err := utils.NewProtoConn(cfg.Server.Address)
	if err != nil {
		return err
	}
	defer conn.Close()

	encrypted, err := crypt.LocalSecretToEncrypted(secret)
	if err != nil {
		return err
	}

	ctx := metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+tokenInfo.Token)
	client := pb.NewSyncServiceClient(conn)

	_, err = client.Upload(ctx, &pb.UploadRequest{
		Entries: []*pb.EncryptedSecret{encrypted},
	})

	return err
}

func fullSync(tokenInfo *auth.TokenInfo, cfg *config.Config, dbStorage storagePkg.Storage, crypt *crypto.Crypto) error {

	serverSecrets, err := downloadAllFromServer(tokenInfo, cfg)
	if err != nil {
		return fmt.Errorf("failed to download from server: %v", err)
	}

	localSecrets, err := dbStorage.GetAllSecrets(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get local secrets: %v", err)
	}

	serverMap := make(map[string]*pb.EncryptedSecret)
	localMap := make(map[string]*models.LocalSecret)

	for _, secret := range serverSecrets {
		serverMap[secret.Id] = secret
	}
	for _, secret := range localSecrets {
		localMap[secret.ID] = secret
	}

	for serverID, serverSecret := range serverMap {
		localSecret := localMap[serverID]

		if localSecret == nil || isServerNewer(localSecret, serverSecret) {
			local, err := crypt.EncryptedToLocalSecret(serverSecret)
			if err != nil {
				fmt.Printf("Warning: failed to decrypt secret %s: %v\n", serverID, err)
				continue
			}
			if err := dbStorage.UpsertSecret(context.Background(), local); err != nil {
				fmt.Printf("Warning: failed to save secret %s: %v\n", serverID, err)
				continue
			}
		}
	}

	var secretsToUpload []*models.LocalSecret

	for localID, localSecret := range localMap {
		serverSecret := serverMap[localID]
		if serverSecret == nil || !isServerNewer(localSecret, serverSecret) {
			secretsToUpload = append(secretsToUpload, localSecret)
		}
	}

	if len(secretsToUpload) > 0 {
		_, err = uploadSecretsToServer(tokenInfo, secretsToUpload, cfg, crypt)
		if err != nil {
			return fmt.Errorf("failed to upload changes: %v", err)
		}
	}

	deletedCount := 0
	for _, serverID := range getDeletedFromServer(tokenInfo, cfg) {
		if localMap[serverID] != nil {
			if err := dbStorage.DeleteSecret(context.Background(), serverID); err != nil {
				fmt.Printf("Warning: failed to delete secret %s: %v\n", serverID, err)
			} else {
				deletedCount++
			}
		}
	}

	return nil
}

func AddFile(c *cli.Context, cfg *config.Config, dbStorage storagePkg.Storage, crypt *crypto.Crypto) error {
	filePath := c.String("file")

	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %v", err)
	}

	encoded := base64.StdEncoding.EncodeToString(data)
	filename := filepath.Base(filePath)

	secret := &models.LocalSecret{
		ID:        uuid.New().String(),
		Type:      "binary",
		Title:     c.String("title"),
		Filename:  filename,
		Content:   encoded,
		Version:   1,
		UpdatedAt: time.Now(),
	}

	if err := dbStorage.UpsertSecret(context.Background(), secret); err != nil {
		return fmt.Errorf("failed to save locally: %v", err)
	}

	fmt.Printf("File saved locally with ID: %s\n", secret.ID)
	fmt.Printf("Filename: %s, Size: %d bytes\n", filename, len(data))

	if token, _ := auth.LoadToken(cfg.TokenFile); token != nil {
		if err := uploadToServer(secret, cfg, crypt); err != nil {
			fmt.Printf("Failed to sync with server: %v\n", err)
		} else {
			fmt.Println("Synced with server")
		}
	}

	return nil
}

func GetSecret(c *cli.Context, dbStorage storagePkg.Storage) error {
	id := c.String("id")
	outputPath := c.String("output")

	secret, err := dbStorage.GetSecretByID(context.Background(), id)
	if err != nil {
		return err
	}

	if secret == nil {
		return fmt.Errorf("secret with ID %s not found", id)
	}

	fmt.Printf("Secret ID: %s\n", secret.ID)
	fmt.Printf("Type: %s\n", secret.Type)
	fmt.Printf("Title: %s\n", secret.Title)
	fmt.Printf("Updated: %s\n", secret.UpdatedAt.Format("2006-01-02 15:04"))

	switch secret.Type {
	case "login":
		fmt.Printf("Username: %s\n", secret.Username)
		fmt.Printf("Password: %s\n", secret.Password)
		if secret.URL != "" {
			fmt.Printf("URL: %s\n", secret.URL)
		}
	case "text":
		fmt.Printf("Content:\n%s\n", secret.Content)
	case "card":
		fmt.Printf("Card Number: %s\n", secret.CardNumber)
		fmt.Printf("Card Holder: %s\n", secret.CardHolder)
		fmt.Printf("Expiry: %s\n", secret.CardExpiry)
		fmt.Printf("CVV: %s\n", secret.CardCVV)
	case "binary":
		if outputPath == "" {
			outputPath = secret.Filename
		}

		data, err := base64.StdEncoding.DecodeString(secret.Content)
		if err != nil {
			return fmt.Errorf("failed to decode file data: %v", err)
		}

		if err := os.WriteFile(outputPath, data, 0644); err != nil {
			return fmt.Errorf("failed to write file: %v", err)
		}

		fmt.Printf("✓ File saved to: %s (%d bytes)\n", outputPath, len(data))
	}

	return nil
}

func UpdateLogin(c *cli.Context, cfg *config.Config, dbStorage storagePkg.Storage, crypt *crypto.Crypto) error {
	id := c.String("id")

	secret, err := dbStorage.GetSecretByID(context.Background(), id)
	if err != nil {
		return err
	}

	if secret.Type != "login" {
		return fmt.Errorf("secret with ID %s is not a login - type: %s", id, secret.Type)
	}

	if title := c.String("title"); title != "" {
		secret.Title = title
	}
	if username := c.String("username"); username != "" {
		secret.Username = username
	}
	if password := c.String("password"); password != "" {
		secret.Password = password
	}
	if url := c.String("url"); url != "" {
		secret.URL = url
	}

	secret.Version++
	secret.UpdatedAt = time.Now()

	return saveAndSync(secret, cfg, dbStorage, crypt)
}

func UpdateText(c *cli.Context, cfg *config.Config, dbStorage storagePkg.Storage, crypt *crypto.Crypto) error {
	id := c.String("id")

	secret, err := dbStorage.GetSecretByID(context.Background(), id)
	if err != nil {
		return err
	}

	if secret.Type != "text" {
		return fmt.Errorf("secret with ID %s is not a text - type: %s", id, secret.Type)
	}

	if title := c.String("title"); title != "" {
		secret.Title = title
	}
	if content := c.String("content"); content != "" {
		secret.Content = content
	}

	secret.Version++
	secret.UpdatedAt = time.Now()

	return saveAndSync(secret, cfg, dbStorage, crypt)
}

func UpdateCard(c *cli.Context, cfg *config.Config, dbStorage storagePkg.Storage, crypt *crypto.Crypto) error {
	id := c.String("id")

	secret, err := dbStorage.GetSecretByID(context.Background(), id)
	if err != nil {
		return err
	}

	if secret.Type != "card" {
		return fmt.Errorf("secret with ID %s is not a card - type: %s", id, secret.Type)
	}

	if title := c.String("title"); title != "" {
		secret.Title = title
	}
	if number := c.String("number"); number != "" {
		secret.CardNumber = number
	}
	if holder := c.String("holder"); holder != "" {
		secret.CardHolder = holder
	}
	if expiry := c.String("expiry"); expiry != "" {
		secret.CardExpiry = expiry
	}
	if cvv := c.String("cvv"); cvv != "" {
		secret.CardCVV = cvv
	}

	secret.Version++
	secret.UpdatedAt = time.Now()

	return saveAndSync(secret, cfg, dbStorage, crypt)
}

func UpdateFile(c *cli.Context, cfg *config.Config, dbStorage storagePkg.Storage, crypt *crypto.Crypto) error {
	id := c.String("id")

	secret, err := dbStorage.GetSecretByID(context.Background(), id)
	if err != nil {
		return err
	}

	if secret.Type != "binary" {
		return fmt.Errorf("secret with ID %s is not a file - type: %s", id, secret.Type)
	}

	if title := c.String("title"); title != "" {
		secret.Title = title
	}

	if filePath := c.String("file"); filePath != "" {
		data, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("failed to read file: %v", err)
		}
		secret.Content = base64.StdEncoding.EncodeToString(data)
		secret.Filename = filepath.Base(filePath)
	}

	secret.Version++
	secret.UpdatedAt = time.Now()

	return saveAndSync(secret, cfg, dbStorage, crypt)
}

func saveAndSync(secret *models.LocalSecret, cfg *config.Config, dbStorage storagePkg.Storage, crypt *crypto.Crypto) error {
	if err := dbStorage.UpsertSecret(context.Background(), secret); err != nil {
		return fmt.Errorf("failed to update locally: %v", err)
	}

	fmt.Printf("Secret updated locally with ID: %s - version: %d\n", secret.ID, secret.Version)

	if token, _ := auth.LoadToken(cfg.TokenFile); token != nil {
		if err := uploadToServer(secret, cfg, crypt); err != nil {
			fmt.Printf("Failed to sync with server: %v\n", err)
			fmt.Println("Run 'gophkeeper sync' to retry.")
		} else {
			fmt.Println("Synced with server")
		}
	} else {
		fmt.Println("Not logged in. Changes saved locally only.")
		fmt.Println("Run 'gophkeeper login' and then 'gophkeeper sync' to sync with server.")
	}

	return nil
}

func downloadAllFromServer(tokenInfo *auth.TokenInfo, cfg *config.Config) ([]*pb.EncryptedSecret, error) {
	conn, err := utils.NewProtoConn(cfg.Server.Address)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	ctx := metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+tokenInfo.Token)
	client := pb.NewSyncServiceClient(conn)

	resp, err := client.Download(ctx, &pb.DownloadRequest{})
	if err != nil {
		return nil, err
	}

	return resp.Entries, nil
}

func uploadSecretsToServer(tokenInfo *auth.TokenInfo, secrets []*models.LocalSecret, cfg *config.Config, crypt *crypto.Crypto) (int, error) {
	if len(secrets) == 0 {
		return 0, nil
	}

	conn, err := utils.NewProtoConn(cfg.Server.Address)
	if err != nil {
		return 0, err
	}
	defer conn.Close()

	var entries []*pb.EncryptedSecret
	for _, secret := range secrets {
		encrypted, err := crypt.LocalSecretToEncrypted(secret)
		if err != nil {
			fmt.Printf("Warning: failed to encrypt secret %s: %v\n", secret.ID, err)
			continue
		}
		entries = append(entries, encrypted)
	}

	if len(entries) == 0 {
		return 0, nil
	}

	ctx := metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+tokenInfo.Token)
	client := pb.NewSyncServiceClient(conn)

	resp, err := client.Upload(ctx, &pb.UploadRequest{Entries: entries})
	if err != nil {
		return 0, err
	}

	successCount := 0
	for _, result := range resp.Results {
		if result.Success {
			successCount++
		} else {
			fmt.Printf("Warning: failed to upload %s: %s\n", result.Id, result.Error)
		}
	}

	return successCount, nil
}

func getDeletedFromServer(tokenInfo *auth.TokenInfo, cfg *config.Config) []string {
	conn, err := utils.NewProtoConn(cfg.Server.Address)
	if err != nil {
		return nil
	}
	defer conn.Close()

	ctx := metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+tokenInfo.Token)
	client := pb.NewSyncServiceClient(conn)

	resp, err := client.Sync(ctx, &pb.SyncRequest{})
	if err != nil {
		return nil
	}

	return resp.DeletedIds
}

func isServerNewer(local *models.LocalSecret, server *pb.EncryptedSecret) bool {
	if server.Version > int32(local.Version) {
		return true // Сервер
	}
	if server.Version < int32(local.Version) {
		return false // Клиент
	}

	//Версии равны
	serverTime := server.UpdatedAt.AsTime()
	if serverTime.After(local.UpdatedAt) {
		return true
	}

	return false
}

func DeleteSecret(c *cli.Context, cfg *config.Config, dbStorage storagePkg.Storage, crypt *crypto.Crypto) error {

	id := c.String("id")

	if token, _ := auth.LoadToken(cfg.TokenFile); token != nil {
		if err := deleteOnServer(token, id, cfg, dbStorage, crypt); err != nil {
			fmt.Printf("Failed to delete on server: %v\n", err)
		} else {
			fmt.Println("Deleted on server")
		}
	} else {
		fmt.Println("Not logged in. Secret deleted locally only.")
		fmt.Println("Run 'gophkeeper login' and 'gophkeeper sync' to sync deletion.")
	}

	if err := dbStorage.DeleteSecret(context.Background(), id); err != nil {
		return fmt.Errorf("failed to delete locally: %v", err)
	}

	fmt.Printf("Deleted locally: %s\n", id)
	return nil
}

func deleteOnServer(tokenInfo *auth.TokenInfo, secretID string, cfg *config.Config, dbStorage storagePkg.Storage, crypt *crypto.Crypto) error {
	secret, err := dbStorage.GetSecretByID(context.Background(), secretID)
	if err != nil {
		return fmt.Errorf("failed to get secret before deletion: %v", err)
	}
	conn, err := utils.NewProtoConn(cfg.Server.Address)

	if err != nil {
		return err
	}
	defer conn.Close()

	encrypted, err := crypt.LocalSecretToEncrypted(secret)
	if err != nil {
		return err
	}
	encrypted.IsDeleted = true
	encrypted.Version++

	ctx := metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+tokenInfo.Token)
	client := pb.NewSyncServiceClient(conn)

	_, err = client.Upload(ctx, &pb.UploadRequest{
		Entries: []*pb.EncryptedSecret{encrypted},
	})

	return err
}
