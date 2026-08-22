// Command staff performs deliberately out-of-band staff access changes.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/prelovedpk/preloved/apps/api/internal/account"
	"github.com/prelovedpk/preloved/apps/api/internal/pg"
	"github.com/prelovedpk/preloved/apps/api/internal/store"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) != 2 || (args[0] != "promote-admin" && args[0] != "create-admin") {
		return fmt.Errorf("usage: staff <create-admin|promote-admin> <pakistani-phone>")
	}
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	phone, err := account.NormalisePhone(args[1])
	if err != nil {
		return fmt.Errorf("phone: %w", err)
	}
	db, err := pg.Open(ctx, databaseURL, databaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	var user store.User
	if args[0] == "create-admin" {
		err = db.Write(ctx, func(q *store.Queries) error {
			created, err := q.InsertUser(ctx, store.InsertUserParams{Phone: phone.String(), Locale: string(account.English)})
			if err != nil {
				if pg.IsUniqueViolation(err, "") {
					return fmt.Errorf("account already exists for %s; use promote-admin", phone)
				}
				return err
			}
			if _, err := q.OpenUserWallet(ctx, &created.ID); err != nil {
				return err
			}
			promoted, err := q.PromoteUserToAdmin(ctx, phone.String())
			user = promoted
			return err
		})
	} else {
		err = db.Write(ctx, func(q *store.Queries) error {
			promoted, err := q.PromoteUserToAdmin(ctx, phone.String())
			user = promoted
			return err
		})
	}
	if err != nil {
		if pg.IsNotFound(err) {
			return fmt.Errorf("no active account exists for %s", phone)
		}
		return err
	}
	handle := "without a handle"
	if user.Handle != nil {
		handle = "@" + *user.Handle
	}
	verb := "promoted"
	if args[0] == "create-admin" {
		verb = "created"
	}
	fmt.Printf("%s admin %s (%s)\n", verb, handle, phone)
	return nil
}
