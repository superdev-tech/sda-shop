package service

import (
	"context"
	"errors"
	"testing"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// ---- คลิป 6.1–6.2: test การสั่งซื้อ โดยไม่ต้องต่อ Supabase ----
// service คุยกับ storage ผ่าน port (interface) เท่านั้น
// test จึงเสียบ fake ที่เก็บข้อมูลไว้ในหน่วยความจำแทนฐานข้อมูลจริงได้

// fakeOrderStore แทน storage จริง: ตะกร้าอยู่ใน slice คำสั่งซื้อที่บันทึกแล้วอยู่ใน saved
type fakeOrderStore struct {
	// ฝัง port ทั้งก้อนไว้ ให้ fake นี้เสียบร่องได้ครบทุก method
	// method ที่ test นี้ไม่ได้เขียนเป็น nil ถ้าเผลอเรียกจะ panic ทันที (รู้ตัวเร็ว)
	StoragePort

	cart     []domain.CartItem
	createFn func(domain.Order) (domain.Order, error) // ถ้าไม่ตั้ง จะบันทึกสำเร็จเสมอ
	saved    []domain.Order
}

func (f *fakeOrderStore) ListCartItems(context.Context, int64) ([]domain.CartItem, error) {
	return f.cart, nil
}

func (f *fakeOrderStore) CreateOrder(_ context.Context, o domain.Order) (domain.Order, error) {
	if f.createFn != nil {
		return f.createFn(o)
	}
	o.ID = int64(len(f.saved) + 1)
	f.saved = append(f.saved, o)
	return o, nil
}

// ตัวอย่างของในตะกร้า: ราคาเป็นสตางค์ เหมือนในฐานข้อมูลจริง
var (
	coffee = domain.CartItem{ProductID: 1, Name: "กาแฟอาราบิก้าดอยช้าง 250 กรัม", PriceSatang: 32000, Quantity: 2, Stock: 40}
	tea    = domain.CartItem{ProductID: 4, Name: "ชาไทยปรุงสำเร็จ 400 กรัม", PriceSatang: 15900, Quantity: 1, Stock: 80}
	mug    = domain.CartItem{ProductID: 11, Name: "แก้วเซรามิกลายช้าง", PriceSatang: 25000, Quantity: 1, Stock: 0}
)

// 6.1 unit test แรก: สั่งซื้อสำเร็จ
func TestCreateOrder_Success(t *testing.T) {
	store := &fakeOrderStore{cart: []domain.CartItem{coffee, tea}}
	svc := New(Ports{StorageLayer: store})

	order, err := svc.CreateOrder(context.Background(), 7)
	if err != nil {
		t.Fatalf("ไม่ควรมี error แต่ได้ %v", err)
	}

	if order.UserID != 7 || order.Status != domain.OrderPending {
		t.Errorf("ได้ user %d สถานะ %q ต้องเป็น user 7 สถานะ pending", order.UserID, order.Status)
	}
	if want := int64(32000*2 + 15900); order.TotalSatang != want {
		t.Errorf("ยอดรวม %d ต้องเป็น %d", order.TotalSatang, want)
	}
	if len(order.Items) != 2 || order.Items[0].ProductName != coffee.Name || order.Items[0].PriceSatang != coffee.PriceSatang {
		t.Errorf("รายการในคำสั่งซื้อไม่ตรงกับตะกร้า: %+v", order.Items)
	}
	if len(store.saved) != 1 {
		t.Errorf("ต้องบันทึกคำสั่งซื้อ 1 ใบ แต่บันทึก %d ใบ", len(store.saved))
	}
}

// 6.2 table-driven test: หลายกรณีในตารางเดียว เพิ่มกรณีใหม่ = เพิ่มหนึ่งแถว
func TestCreateOrder_Cases(t *testing.T) {
	tests := []struct {
		name      string
		cart      []domain.CartItem
		createFn  func(domain.Order) (domain.Order, error)
		wantErr   error
		wantSaved int
	}{
		{
			name:    "ตะกร้าว่าง",
			cart:    nil,
			wantErr: ErrCartEmpty,
		},
		{
			name:    "สินค้าหมด",
			cart:    []domain.CartItem{coffee, mug},
			wantErr: ErrOutOfStock,
		},
		{
			name: "สต็อกหมดระหว่างบันทึก (มีคนซื้อตัดหน้า)",
			cart: []domain.CartItem{coffee},
			createFn: func(domain.Order) (domain.Order, error) {
				return domain.Order{}, domain.ErrOutOfStock
			},
			wantErr: ErrOutOfStock,
		},
		{
			name:      "สำเร็จ",
			cart:      []domain.CartItem{coffee, tea},
			wantSaved: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeOrderStore{cart: tt.cart, createFn: tt.createFn}
			svc := New(Ports{StorageLayer: store})

			_, err := svc.CreateOrder(context.Background(), 7)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v ต้องเป็น %v", err, tt.wantErr)
			}
			if len(store.saved) != tt.wantSaved {
				t.Errorf("บันทึก %d ใบ ต้องเป็น %d ใบ", len(store.saved), tt.wantSaved)
			}
		})
	}
}
