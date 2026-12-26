package inventory

import (
	"context"
	"errors"

	. "github.com/abbatyya/northstar-commerce/internal/modules/inventory/persistence/models"
	"gorm.io/gorm"
)

// ErrStaleBalance means the row changed since it was read: reload and retry.
var ErrStaleBalance = errors.New("inventory balance was modified concurrently")

// UpdateBalance saves OnHand and Reserved only if Version is unchanged.
// Use it instead of db.Save, which ignores Version.
func UpdateBalance(ctx context.Context, db *gorm.DB, b *InventoryBalanceModel) error {
	res := db.WithContext(ctx).
		Model(&InventoryBalanceModel{}).
		Where("id = ? AND merchant_id = ? AND version = ?", b.ID, b.MerchantID, b.Version).
		Updates(map[string]any{
			"on_hand":  b.OnHand,
			"reserved": b.Reserved,
			"version":  gorm.Expr("version + 1"),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrStaleBalance
	}
	b.Version++
	return nil
}
