// แปลงสตางค์เป็นข้อความเงินบาท เช่น 12900 -> ฿129.00
export function formatBaht(satang: number): string {
  return new Intl.NumberFormat('th-TH', { style: 'currency', currency: 'THB' }).format(satang / 100)
}

export function formatDate(iso: string): string {
  return new Date(iso).toLocaleString('th-TH', { dateStyle: 'medium', timeStyle: 'short' })
}

// รูปประจำหมวด ใช้กับปุ่มหมวดหมู่ (API ไม่ได้ส่งรูปหมวดมา)
const CATEGORY_IMAGE: Record<string, string> = {
  coffee: '/images/coffee.svg',
  tea: '/images/tea.svg',
  snacks: '/images/snack.svg',
  accessories: '/images/accessory.svg',
}
export function categoryImage(slug: string): string {
  return CATEGORY_IMAGE[slug] ?? '/images/placeholder.svg'
}
