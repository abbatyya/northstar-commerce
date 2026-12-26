//go:build integration

// Run against an empty, freshly migrated database:
//
//	DATABASE_URL=postgres://... go test -tags integration ./internal/integration
package integration

import (
	"context"
	"errors"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	ca "github.com/abbatyya/northstar-commerce/internal/modules/cart"
	ct "github.com/abbatyya/northstar-commerce/internal/modules/catalogue"
	fu "github.com/abbatyya/northstar-commerce/internal/modules/fulfillment"
	id "github.com/abbatyya/northstar-commerce/internal/modules/identity"
	in "github.com/abbatyya/northstar-commerce/internal/modules/inventory"
	me "github.com/abbatyya/northstar-commerce/internal/modules/merchant"
	or "github.com/abbatyya/northstar-commerce/internal/modules/order"
	pa "github.com/abbatyya/northstar-commerce/internal/modules/payment"
	pe "github.com/abbatyya/northstar-commerce/internal/modules/platformevent"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var db *gorm.DB
var t *testing.T
var n int

func put(v any) {
	n++
	if e := db.Create(v).Error; e != nil {
		t.Errorf("create %T: %v", v, e)
		return
	}
	s := &gorm.Statement{DB: db}
	s.Parse(v)
	rows := map[string]any{}
	if e := db.Table(s.Table).Limit(1).Take(&rows).Error; e != nil {
		t.Error(e)
	}
	var cols []string
	db.Raw("select column_name from information_schema.columns where table_name=?", s.Table).Scan(&cols)
	have := map[string]bool{}
	for _, c := range s.Schema.DBNames {
		have[c] = true
	}
	var miss, extra []string
	in := map[string]bool{}
	for _, c := range cols {
		in[c] = true
		if !have[c] {
			miss = append(miss, c)
		}
	}
	for c := range have {
		if !in[c] {
			extra = append(extra, c)
		}
	}
	sort.Strings(miss)
	if len(miss)+len(extra) > 0 {
		t.Error("column mismatch", s.Table, "db-only:", strings.Join(miss, ","), "go-only:", extra)
	}
	// read back into the model type
	out := s.Schema.ModelType
	_ = out
}
func TestSchema(tt *testing.T) {
	t = tt
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	var e error
	db, e = gorm.Open(postgres.Open(url), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if e != nil {
		t.Fatal(e)
	}
	str := func(s string) *string { return &s }
	later := time.Now().Add(time.Hour)
	u := id.User{Email: "a@x.io", EmailNormalized: "a@x.io", DisplayName: "A"}
	put(&u)
	put(&id.User{Email: "b@x.io", EmailNormalized: "b@x.io", DisplayName: "B"})
	put(&id.UserCredentials{UserID: u.ID, PasswordHash: "h"})
	put(&id.UserSessions{UserID: u.ID, TokenHash: []byte("s"), ExpiresAt: later, IPAddress: str("127.0.0.1")})
	put(&id.EmailVerificationToken{UserID: u.ID, TokenHash: []byte("e"), ExpiresAt: later})
	put(&id.PasswordResetToken{UserID: u.ID, TokenHash: []byte("p"), ExpiresAt: later})
	m := me.Merchant{LegalName: "L", DisplayName: "D", Slug: "m", DefaultCurrency: "NGN"}
	put(&m)
	mm := me.MerchantMemberships{MerchantID: m.ID, UserID: u.ID, InvitedBy: &u.ID}
	put(&mm)
	r := me.MerchantRoles{MerchantID: m.ID, Code: "owner", Name: "Owner"}
	put(&r)
	put(&me.MerchantRoles{MerchantID: m.ID, Code: "staff", Name: "Staff"})
	put(&me.MerchantMembershipRole{MembershipID: mm.ID, RoleID: r.ID, MerchantID: m.ID})
	c := ct.Category{Name: "c", Slug: "c"}
	put(&c)
	p := ct.Product{Title: "p", Slug: "p"}
	put(&p)
	put(&ct.ProductMedia{ProductID: p.ID, ObjectKey: "k", MediaType: "image/png"})
	o := ct.Offer{MerchantID: m.ID, ProductID: p.ID, Title: "o", Status: ct.OfferStatusPaused}
	put(&o)
	sk := ct.Skus{MerchantID: m.ID, OfferID: o.ID, SkuCode: "A", Title: "a", PriceMinor: 100, Currency: "NGN"}
	put(&sk)
	put(&ct.Skus{MerchantID: m.ID, OfferID: o.ID, SkuCode: "B", Title: "b", PriceMinor: 100, Currency: "NGN"})
	loc := in.InventoryLocation{MerchantID: m.ID, Code: "L1", Name: "n"}
	put(&loc)
	put(&in.InventoryBalance{MerchantID: m.ID, SKUID: sk.ID, LocationID: loc.ID, OnHand: 5})
	put(&in.InventoryMovement{MerchantID: m.ID, SKUID: sk.ID, LocationID: loc.ID, MovementType: in.MovementTypeReceipt, QuantityDelta: 5})
	ord := or.Order{OrderNumber: "1", UserID: u.ID, MerchantID: m.ID, Currency: "NGN", SubtotalMinor: 200, TotalMinor: 200, Status: or.OrderStatusFulfilled}
	put(&ord)
	res := in.InventoryReservation{MerchantID: m.ID, OrderID: &ord.ID, ExpiresAt: later}
	put(&res)
	put(&in.InventoryReservationItem{ReservationID: res.ID, MerchantID: m.ID, SKUID: sk.ID, LocationID: loc.ID, Quantity: 1})
	cart := ca.Cart{UserID: &u.ID, MerchantID: m.ID, Status: ca.CartStatusAbandoned}
	put(&cart)
	put(&ca.CartItem{MerchantID: m.ID, CartID: cart.ID, SKUID: sk.ID, Quantity: 1})
	oi := or.OrderItem{MerchantID: m.ID, OrderID: ord.ID, SkuID: &sk.ID, Currency: "NGN", ProductTitleSnapshot: "p", SkuCodeSnapshot: "A", Quantity: 2, UnitPriceMinor: 100, LineTotalMinor: 200}
	put(&oi)
	put(&or.CustomerAddress{UserID: u.ID, RecipientName: "r", PhoneE164: "+234", Line1: "l", City: "c", CountryCode: "NG"})
	put(&or.OrderAddressSnapshot{OrderID: ord.ID, AddressType: or.OrderAddressTypeShipping, RecipientName: "r", PhoneE164: "+234", Line1: "l", City: "c", CountryCode: "NG"})
	pay := pa.Payment{OrderID: ord.ID, Provider: "x", AmountMinor: 200, Currency: "NGN"}
	put(&pay)
	put(&pa.PaymentAttempt{PaymentID: pay.ID, AttemptNumber: 1, Status: pa.PaymentAttemptStatusInitiated})
	put(&pa.Refund{PaymentID: pay.ID, AmountMinor: 1, Currency: "NGN"})
	sh := fu.Shipment{OrderID: ord.ID, MerchantID: m.ID}
	put(&sh)
	put(&fu.ShipmentItem{OrderID: ord.ID, ShipmentID: sh.ID, OrderItemID: oi.ID, Quantity: 1})
	put(&pe.IdempotencyKey{Scope: "s", IdempotencyKey: "k", RequestHash: []byte("h"), ExpiresAt: later})
	put(&pe.OutboxEvent{AggregateType: "o", AggregateID: uuid.New(), EventType: "e", Payload: []byte(`{}`)})
	put(&pe.WebhookInbox{Provider: "x", ProviderEventID: "1", EventType: "e", Payload: []byte(`{}`)})
	put(&pe.AuditEvent{Action: "a", ResourceType: "r"})
	var back ct.Product
	if e := db.First(&back, "id = ?", p.ID).Error; e != nil || back.CategoryID != nil {
		t.Error("read", e)
	}
	var uu id.User
	if e := db.First(&uu, "id = ?", u.ID).Error; e != nil || uu.ID != u.ID {
		t.Error("read", e)
	}
	bad := fu.Shipment{OrderID: ord.ID, MerchantID: uuid.New()}
	if db.Create(&bad).Error == nil {
		t.Error("cross-merchant shipment accepted")
	}
	m2 := me.Merchant{LegalName: "X", DisplayName: "X", Slug: "x", DefaultCurrency: "NGN"}
	db.Create(&m2)
	o2 := ct.Offer{MerchantID: m2.ID, ProductID: p.ID, Title: "o2"}
	db.Create(&o2)
	s2 := ct.Skus{MerchantID: m2.ID, OfferID: o2.ID, SkuCode: "Z", Title: "z", PriceMinor: 100, Currency: "NGN"}
	db.Create(&s2)
	for _, mid := range []uuid.UUID{m.ID, m2.ID} {
		e1 := db.Create(&ca.CartItem{MerchantID: mid, CartID: cart.ID, SKUID: s2.ID, Quantity: 1}).Error
		e2 := db.Create(&or.OrderItem{MerchantID: mid, OrderID: ord.ID, SkuID: &s2.ID, Currency: "NGN", ProductTitleSnapshot: "p", SkuCodeSnapshot: "Z", Quantity: 1, UnitPriceMinor: 100, LineTotalMinor: 100}).Error
		if e1 == nil || e2 == nil {
			t.Error("foreign SKU accepted")
		}
	}
	tmp := ct.Skus{MerchantID: m.ID, OfferID: o.ID, SkuCode: "T", Title: "t", PriceMinor: 100, Currency: "NGN"}
	db.Create(&tmp)
	it := or.OrderItem{MerchantID: m.ID, OrderID: ord.ID, SkuID: &tmp.ID, Currency: "NGN", ProductTitleSnapshot: "p", SkuCodeSnapshot: "T", Quantity: 1, UnitPriceMinor: 100, LineTotalMinor: 100}
	db.Create(&it)
	delErr := db.Delete(&tmp).Error
	var got or.OrderItem
	db.First(&got, "id = ?", it.ID)
	if delErr != nil || got.SkuID != nil || got.MerchantID != m.ID {
		t.Error("sku delete", delErr)
	}
	chk := func(name string, ok bool) {
		t.Helper()
		if !ok {
			t.Error("failed:", name)
		}
	}
	ord2 := or.Order{OrderNumber: "2", UserID: u.ID, MerchantID: m.ID, Currency: "NGN"}
	db.Create(&ord2)
	sh2 := fu.Shipment{OrderID: ord2.ID, MerchantID: m.ID}
	db.Create(&sh2)
	chk("wrong-order shipment item rejected (a)", db.Create(&fu.ShipmentItem{OrderID: ord2.ID, ShipmentID: sh2.ID, OrderItemID: oi.ID, Quantity: 1}).Error != nil)
	chk("wrong-order shipment item rejected (b)", db.Create(&fu.ShipmentItem{OrderID: ord.ID, ShipmentID: sh2.ID, OrderItemID: oi.ID, Quantity: 1}).Error != nil)
	chk("order item currency rejected", db.Create(&or.OrderItem{MerchantID: m.ID, OrderID: ord.ID, Currency: "USD", ProductTitleSnapshot: "p", SkuCodeSnapshot: "A", Quantity: 1, UnitPriceMinor: 1, LineTotalMinor: 1}).Error != nil)
	chk("refund currency rejected", db.Create(&pa.Refund{PaymentID: pay.ID, AmountMinor: 1, Currency: "USD"}).Error != nil)
	chk("over-refund rejected", db.Create(&pa.Refund{PaymentID: pay.ID, AmountMinor: 200, Currency: "NGN"}).Error != nil)
	chk("lowering payment rejected", db.Model(&pay).Update("amount_minor", 0).Error != nil)
	for _, iso := range []string{"READ COMMITTED", "REPEATABLE READ"} {
		p2 := pa.Payment{OrderID: ord.ID, Provider: iso, AmountMinor: 100, Currency: "NGN"}
		db.Create(&p2)
		var wg sync.WaitGroup
		var mu sync.Mutex
		ok := 0
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				e := db.Transaction(func(tx *gorm.DB) error {
					tx.Exec("SET TRANSACTION ISOLATION LEVEL " + iso)
					var c int64
					tx.Model(&pa.Refund{}).Where("payment_id=?", p2.ID).Count(&c)
					time.Sleep(50 * time.Millisecond)
					return tx.Create(&pa.Refund{PaymentID: p2.ID, AmountMinor: 60, Currency: "NGN"}).Error
				})
				if e == nil {
					mu.Lock()
					ok++
					mu.Unlock()
				}
			}()
		}
		wg.Wait()
		chk("one of 8 concurrent refunds wins, "+iso, ok == 1)
	}
	var bal in.InventoryBalance
	db.First(&bal)
	stale := bal
	bal.OnHand = 9
	e1 := in.UpdateBalance(context.Background(), db, &bal)
	stale.OnHand = 1
	e2 := in.UpdateBalance(context.Background(), db, &stale)
	chk("balance update ok", e1 == nil)
	chk("stale update rejected", errors.Is(e2, in.ErrStaleBalance))
	chk("duplicate live email rejected", db.Create(&id.User{Email: "b@x.io", EmailNormalized: "b@x.io", DisplayName: "B"}).Error != nil)
	db.Where("email_normalized=?", "b@x.io").Delete(&id.User{})
	chk("email reusable after soft delete", db.Create(&id.User{Email: "b@x.io", EmailNormalized: "b@x.io", DisplayName: "B"}).Error == nil)

	chk("payment currency rejected", db.Create(&pa.Payment{OrderID: ord.ID, Provider: "usd", AmountMinor: 1, Currency: "USD"}).Error != nil)
	ship := func(o or.Order, item uuid.UUID, q int) (fu.Shipment, error) {
		var s fu.Shipment
		err := db.Transaction(func(tx *gorm.DB) error {
			s = fu.Shipment{OrderID: o.ID, MerchantID: o.MerchantID}
			if e := tx.Create(&s).Error; e != nil {
				return e
			}
			return tx.Create(&fu.ShipmentItem{OrderID: o.ID, ShipmentID: s.ID, OrderItemID: item, Quantity: q}).Error
		})
		return s, err
	}
	_, err := ship(ord, oi.ID, 2)
	chk("over-shipping rejected", err != nil)
	s3, err := ship(ord, oi.ID, 1)
	chk("remaining unit ships", err == nil)
	db.Model(&s3).Update("status", fu.ShipmentStatusCancelled)
	_, err = ship(ord, oi.ID, 1)
	chk("cancelled quantity can ship again", err == nil)
	chk("reactivating cancelled shipment rejected", db.Model(&s3).Update("status", fu.ShipmentStatusReady).Error != nil)
	chk("reducing ordered below shipped rejected", db.Model(&oi).Updates(map[string]any{"quantity": 1, "line_total_minor": 100}).Error != nil)
	for i, iso := range []string{"READ COMMITTED", "REPEATABLE READ"} {
		it := or.OrderItem{MerchantID: m.ID, OrderID: ord.ID, Currency: "NGN", ProductTitleSnapshot: "p", SkuCodeSnapshot: iso, Quantity: 1, UnitPriceMinor: int64(i + 1), LineTotalMinor: int64(i + 1)}
		put(&it)
		var wg sync.WaitGroup
		var mu sync.Mutex
		won := 0
		for j := 0; j < 8; j++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				e := db.Transaction(func(tx *gorm.DB) error {
					tx.Exec("SET TRANSACTION ISOLATION LEVEL " + iso)
					s := fu.Shipment{OrderID: ord.ID, MerchantID: m.ID}
					if e := tx.Create(&s).Error; e != nil {
						return e
					}
					time.Sleep(50 * time.Millisecond)
					return tx.Create(&fu.ShipmentItem{OrderID: ord.ID, ShipmentID: s.ID, OrderItemID: it.ID, Quantity: 1}).Error
				})
				if e == nil {
					mu.Lock()
					won++
					mu.Unlock()
				}
			}()
		}
		wg.Wait()
		chk("one of 8 concurrent shipments wins, "+iso, won == 1)
	}
	put(&ca.Cart{UserID: &u.ID, MerchantID: m.ID})
	chk("second active cart rejected", db.Create(&ca.Cart{UserID: &u.ID, MerchantID: m.ID}).Error != nil)
	chk("duplicate reservation line rejected", db.Create(&in.InventoryReservationItem{ReservationID: res.ID, MerchantID: m.ID, SKUID: sk.ID, LocationID: loc.ID, Quantity: 1}).Error != nil)
	chk("bad currency rejected", db.Create(&me.Merchant{LegalName: "c", DisplayName: "c", Slug: "cur", DefaultCurrency: "ngn"}).Error != nil)
	mixed := id.User{Email: "  Mixed@X.io ", DisplayName: "M"}
	put(&mixed)
	chk("email normalised", mixed.EmailNormalized == "mixed@x.io" && mixed.Email == "Mixed@X.io")
	chk("mismatched email rejected", db.Model(&mixed).Update("email", "other@x.io").Error != nil)
	var before, after time.Time
	db.Raw("select updated_at from merchants where id=?", m.ID).Scan(&before)
	db.Exec("update merchants set display_name='raw' where id=?", m.ID)
	db.Raw("select updated_at from merchants where id=?", m.ID).Scan(&after)
	chk("updated_at bumped by raw SQL", after.After(before))

}
