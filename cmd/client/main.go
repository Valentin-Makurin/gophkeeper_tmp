package main

import (
	"context"

	"fmt"
	"log"
	"os"

	"github.com/Valentin-Makurin/gophkeeper/internal/client/actions"

	"github.com/Valentin-Makurin/gophkeeper/internal/client/config"
	"github.com/Valentin-Makurin/gophkeeper/internal/client/crypto"
	storagePkg "github.com/Valentin-Makurin/gophkeeper/internal/client/storage"
	"github.com/urfave/cli/v2"
)

var (
	cfg       *config.Config
	dbStorage storagePkg.Storage
	crypt     *crypto.Crypto
)

func main() {
	cfg = config.Load()
	crypt = crypto.New(cfg.MasterPassword)

	app := &cli.App{
		Name:  "gophkeeper",
		Usage: "Secure password manager",
		Before: func(c *cli.Context) error {
			ctx := context.Background()

			var err error
			dbStorage, err = storagePkg.NewPostgresStorage(ctx, *cfg)
			if err != nil {
				return fmt.Errorf("failed to connect to local database: %v", err)
			}

			if dbStorage == nil {
				return fmt.Errorf("storage is nil after creation")
			}

			return nil
		},
		After: func(c *cli.Context) error {
			if dbStorage != nil {
				return dbStorage.Close()
			}
			return nil
		},
		Commands: []*cli.Command{
			{
				Name:  "register",
				Usage: "Register new user",
				Action: func(c *cli.Context) error {
					return actions.Register(c, cfg)
				},
			},
			{
				Name:  "login",
				Usage: "Login to server",
				Action: func(c *cli.Context) error {
					return actions.Login(c, cfg)
				},
			},
			{
				Name:  "logout",
				Usage: "Logout",
				Action: func(c *cli.Context) error {
					return actions.Logout(c, cfg)
				},
			},
			{
				Name:  "add",
				Usage: "Add new secret",
				Subcommands: []*cli.Command{
					{
						Name:  "login",
						Usage: "Add login/password",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "title", Required: true},
							&cli.StringFlag{Name: "username", Required: true},
							&cli.StringFlag{Name: "password", Required: true},
							&cli.StringFlag{Name: "url"},
						},
						Action: func(c *cli.Context) error {
							return actions.AddLogin(c, cfg, dbStorage, crypt)
						},
					},
					{
						Name:  "text",
						Usage: "Add text secret",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "title", Required: true},
							&cli.StringFlag{Name: "content", Required: true},
						},
						Action: func(c *cli.Context) error {
							return actions.AddText(c, cfg, dbStorage, crypt)
						},
					},
					{
						Name:  "card",
						Usage: "Add bank card",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "title", Required: true},
							&cli.StringFlag{Name: "number", Required: true},
							&cli.StringFlag{Name: "holder", Required: true},
							&cli.StringFlag{Name: "expiry", Required: true},
							&cli.StringFlag{Name: "cvv", Required: true},
						},
						Action: func(c *cli.Context) error {
							return actions.AddCard(c, cfg, dbStorage, crypt)
						},
					},
					{
						Name:  "file",
						Usage: "Add file as binary secret",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "title", Required: true},
							&cli.StringFlag{Name: "file", Required: true},
						},
						Action: func(c *cli.Context) error {
							return actions.AddFile(c, cfg, dbStorage, crypt)
						},
					},
				},
			},
			{
				Name:  "update",
				Usage: "Update existing secret",
				Subcommands: []*cli.Command{
					{
						Name:  "login",
						Usage: "Update login secret",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "id", Required: true},
							&cli.StringFlag{Name: "title"},
							&cli.StringFlag{Name: "username"},
							&cli.StringFlag{Name: "password"},
							&cli.StringFlag{Name: "url"},
						},
						Action: func(c *cli.Context) error {
							return actions.UpdateLogin(c, cfg, dbStorage, crypt)
						},
					},
					{
						Name:  "text",
						Usage: "Update text secret",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "id", Required: true},
							&cli.StringFlag{Name: "title"},
							&cli.StringFlag{Name: "content"},
						},
						Action: func(c *cli.Context) error {
							return actions.UpdateText(c, cfg, dbStorage, crypt)
						},
					},
					{
						Name:  "card",
						Usage: "Update card secret",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "id", Required: true},
							&cli.StringFlag{Name: "title"},
							&cli.StringFlag{Name: "number"},
							&cli.StringFlag{Name: "holder"},
							&cli.StringFlag{Name: "expiry"},
							&cli.StringFlag{Name: "cvv"},
						},
						Action: func(c *cli.Context) error {
							return actions.UpdateCard(c, cfg, dbStorage, crypt)
						},
					},
					{
						Name:  "file",
						Usage: "Update file secret",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "id", Required: true},
							&cli.StringFlag{Name: "title"},
							&cli.StringFlag{Name: "file"},
						},
						Action: func(c *cli.Context) error {
							return actions.UpdateFile(c, cfg, dbStorage, crypt)
						},
					},
				},
			},
			{
				Name:  "get",
				Usage: "Get/export secret",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "id", Required: true},
					&cli.StringFlag{Name: "output", Aliases: []string{"o"}},
				},
				Action: func(c *cli.Context) error {
					return actions.GetSecret(c, dbStorage)
				},
			},
			{
				Name:  "list",
				Usage: "List all secrets",
				Action: func(c *cli.Context) error {
					return actions.ListSecrets(c, dbStorage)
				},
			},
			{
				Name:  "sync",
				Usage: "Sync with server",
				Action: func(c *cli.Context) error {
					return actions.Sync(c, cfg, dbStorage, crypt)
				},
			},
			{
				Name:  "delete",
				Usage: "Delete secret by ID",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "id", Required: true},
				},
				Action: func(c *cli.Context) error {
					return actions.DeleteSecret(c, cfg, dbStorage, crypt)
				},
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
