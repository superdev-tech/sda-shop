package service

import (
	"context"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// ตุ่มเรื่องสถานะระบบ

// CheckHealth อ่านเวอร์ชันจากฐานข้อมูล อ่านได้แปลว่าฐานข้อมูลยังต่อได้
func (a *Adapter) CheckHealth(ctx context.Context) (domain.Health, error) {
	// ● breakpoint 3 (ไล่ /healthz): service ขอข้อมูลจาก storage
	version, err := a.ports.StorageLayer.AppVersion(ctx)
	if err != nil {
		return domain.Health{}, err
	}
	return domain.Health{Status: "ok", AppVersion: version}, nil
}
