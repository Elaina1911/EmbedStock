package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var errCancelled = errors.New("migration cancelled")

type confirmMigration func(source, destination string) (bool, error)

// Only the default portable directory is eligible for legacy discovery.
// A cancelled or failed copy must never fall through to store.Open, which
// would create an empty database and suppress all future migration prompts.
func prepareData(dir, restore, legacy string, confirm confirmMigration) error {
	dest := filepath.Join(dir, "inventory.db")
	if restore == "" && legacy != "" {
		_, err := os.Stat(dest)
		if err == nil {
			return nil
		}
		if !os.IsNotExist(err) {
			return err
		}
		if _, err = os.Stat(legacy); err == nil {
			if confirm == nil {
				return fmt.Errorf("existing inventory at %s. Start with -restore \"%s\" to migrate, or -data to select the original directory", legacy, legacy)
			}
			ok, err := confirm(legacy, dest)
			if err != nil {
				return err
			}
			if !ok {
				return errCancelled
			}
			restore = legacy
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if restore != "" {
		if err := restoreSnapshot(restore, dest); err != nil {
			return fmt.Errorf("无法从 %s 恢复库存到 %s：%w", restore, dest, err)
		}
	}
	return nil
}
