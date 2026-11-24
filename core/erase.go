package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Phygital-Brain/phygital-mail/core/store"
)

// EraseSecrets deletes every keychain entry this data directory wrote: each
// mail account's, address book's, model service's, MCP server's and
// extension's secrets, the model keys left in the trash and the proxy
// password, through the same paths their own Remove takes, so their rows go
// too. Settings › Security's "Delete all my data" calls it before the
// interface deletes the data directory itself (cmd/phygital-mail erase.go):
// the files go with the directory, the keychain entries would not.
// It keeps going past a failure and returns them all; the interface deletes
// nothing more when it fails, so the user can try again.
func (s *Service) EraseSecrets(ctx context.Context) error {
	var errs []error
	books, err := s.ListAddressBooks(ctx)
	errs = append(errs, err)
	for _, b := range books {
		if b.Account == 0 { // a linked one goes with its account
			errs = append(errs, s.RemoveAddressBook(ctx, b.ID))
		}
	}
	accs, err := s.ListAccounts(ctx)
	errs = append(errs, err)
	for _, a := range accs {
		errs = append(errs, s.RemoveAccount(ctx, a.ID))
	}
	models, err := s.ListModelServices(ctx)
	errs = append(errs, err)
	for _, m := range models {
		errs = append(errs, s.removeModelService(ctx, m.ID, m.ManagedBy))
	}
	errs = append(errs, s.sweepModelKeys(ctx))
	servers, err := s.ListMCPServers(ctx)
	errs = append(errs, err)
	for _, m := range servers {
		errs = append(errs, s.removeMCPServer(ctx, m.ID, m.ManagedBy))
	}
	errs = append(errs, s.erasePluginSecrets(ctx))
	if err := keychainDelete(s.proxyKeyringUser()); err != nil && !errors.Is(err, ErrSecretNotFound) {
		errs = append(errs, fmt.Errorf("delete the proxy password: %w", err))
	}
	return errors.Join(errs...)
}

// erasePluginSecrets deletes every plugin's listed secrets, built-in ones'
// too: their files go with the data directory.
func (s *Service) erasePluginSecrets(ctx context.Context) error {
	rows, err := s.db.Query(ctx, "SELECT name, secret_keys FROM plugins")
	if err != nil {
		return err
	}
	var errs []error
	for _, r := range rows.Values {
		var keys []string
		if raw := store.Str(r[1]); raw != "" {
			if err := json.Unmarshal([]byte(raw), &keys); err != nil {
				errs = append(errs, err)
				continue
			}
		}
		errs = append(errs, s.dropSecrets(ctx, store.Str(r[0]), keys, keys))
	}
	return errors.Join(errs...)
}
