package services

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/dv1x3r/w2go/w2"
)

func (s *Service) setItemSlots(ctx context.Context, tx *sql.Tx, itemID int, slots []w2.Dropdown) error {
	if _, err := tx.ExecContext(ctx, "delete from item_acceptable_slot where item_id = ?;", itemID); err != nil {
		return fmt.Errorf("delete slots: %w", err)
	}
	for _, slot := range slots {
		_, err := tx.ExecContext(ctx, `
				insert or ignore into item_acceptable_slot (item_id, avatar_slot_id)
				values (?, ?);
			`, itemID, slot.ID.V)
		if err != nil {
			return fmt.Errorf("insert slot %d: %w", slot.ID.V, err)
		}
	}
	return nil
}
