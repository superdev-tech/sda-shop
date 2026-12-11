package handler

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
	"github.com/superdev-tech/sda-shop/backend/internal/service"
)

// ตุ่มเรื่องสินค้า

// ค่า default ของหน้ารายการสินค้า ถ้าหน้าเว็บไม่ส่ง page หรือ limit มา
const (
	defaultPage  = 1
	defaultLimit = 8
	maxLimit     = 50
)

type createProductRequest struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	PriceSatang int64  `json:"price_satang"`
	Stock       int    `json:"stock"`
	CategoryID  int64  `json:"category_id"`
	ImageURL    string `json:"image_url"`
	IsFeatured  bool   `json:"is_featured"`
}

// ListProducts GET /api/products?page=&limit=&category=&q=
// → 200 {"data": [...], "meta": {"page", "limit", "total"}}
func (a *Adapter) ListProducts(c *fiber.Ctx) error {
	page, err := queryInt(c, "page", defaultPage)
	if err != nil || page < 1 {
		return WriteError(c, fiber.StatusBadRequest, "invalid_query", "page ต้องเป็นตัวเลขตั้งแต่ 1 ขึ้นไป")
	}
	limit, err := queryInt(c, "limit", defaultLimit)
	if err != nil || limit < 1 {
		return WriteError(c, fiber.StatusBadRequest, "invalid_query", "limit ต้องเป็นตัวเลขตั้งแต่ 1 ขึ้นไป")
	}
	if limit > maxLimit {
		limit = maxLimit
	}

	filter := domain.ProductFilter{
		Page:     page,
		Limit:    limit,
		Category: c.Query("category"),
		Query:    c.Query("q"),
	}
	products, total, err := a.ports.ServiceLayer.ListProducts(c.UserContext(), filter)
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(fiber.Map{
		"data": products,
		"meta": fiber.Map{"page": page, "limit": limit, "total": total},
	})
}

// ListFeaturedProducts GET /api/products/featured → 200 {"data": [...]}
func (a *Adapter) ListFeaturedProducts(c *fiber.Ctx) error {
	products, err := a.ports.ServiceLayer.ListFeaturedProducts(c.UserContext())
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(fiber.Map{"data": products})
}

// GetProduct GET /api/products/:product_slug → 200 {"data": product}
// ไม่มี slug นี้ → 400 เพราะ 404 สงวนไว้ให้ "ไม่มีเส้น API นี้" เท่านั้น (คลิป 3.8)
func (a *Adapter) GetProduct(c *fiber.Ctx) error {
	product, err := a.ports.ServiceLayer.GetProductBySlug(c.UserContext(), c.Params("product_slug"))
	switch {
	case errors.Is(err, service.ErrProductNotFound):
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "ไม่พบสินค้า slug นี้")
	case err != nil:
		return internalError(c, err)
	}
	return c.JSON(fiber.Map{"data": product})
}

// CreateProduct POST /api/admin/products → 201 {"data": product} พร้อม header Location (admin เท่านั้น)
func (a *Adapter) CreateProduct(c *fiber.Ctx) error {
	var req createProductRequest
	if err := c.BodyParser(&req); err != nil {
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "อ่าน body ไม่ได้ ต้องส่งเป็น JSON")
	}
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Slug) == "" || req.CategoryID < 1 {
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "ต้องกรอก name, slug และ category_id ให้ครบ")
	}
	if req.PriceSatang < 0 || req.Stock < 0 {
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "price_satang และ stock ต้องไม่ติดลบ")
	}

	product, err := a.ports.ServiceLayer.CreateProduct(c.UserContext(), domain.Product{
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		PriceSatang: req.PriceSatang,
		Stock:       req.Stock,
		ImageURL:    req.ImageURL,
		IsFeatured:  req.IsFeatured,
		Category:    domain.Category{ID: req.CategoryID},
	})
	switch {
	case errors.Is(err, service.ErrSlugTaken):
		return WriteError(c, fiber.StatusConflict, "slug_taken", "slug นี้มีสินค้าอื่นใช้แล้ว")
	case errors.Is(err, service.ErrCategoryNotFound):
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "ไม่พบหมวดหมู่ตาม category_id")
	case err != nil:
		return internalError(c, err)
	}
	c.Location("/api/products/" + product.Slug)
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": product})
}

// queryInt อ่าน query string เป็นตัวเลข ไม่ได้ส่งมาใช้ค่า def แทน
func queryInt(c *fiber.Ctx, name string, def int) (int, error) {
	raw := c.Query(name)
	if raw == "" {
		return def, nil
	}
	return strconv.Atoi(raw)
}
