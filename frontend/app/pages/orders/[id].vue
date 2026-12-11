<script setup lang="ts">
// รายละเอียดคำสั่งซื้อ (ต้อง login)
//   เส้น 14: GET /api/orders/:order_id
import { ORDER_STATUS_LABEL, type One, type Order, type OrderStatus } from '~/composables/types'
import { PH_ORDERS } from '~/composables/placeholders'

const route = useRoute()
const { request } = useApi()
const id = computed(() => route.params.id as string)
const order = useApiData(
  () => request<One<Order>>(`/api/orders/${id.value}`),
  [id],
  () => ({ data: { ...(PH_ORDERS.find((o) => o.id === Number(id.value)) ?? PH_ORDERS[0]!), id: Number(id.value) || 1 } }),
)

// ลำดับสถานะของคำสั่งซื้อ ใช้วาดเส้นความคืบหน้า (ยกเลิกแสดงแยก)
const STEPS: OrderStatus[] = ['pending', 'paid', 'shipped', 'completed']
const stepIndex = computed(() => STEPS.indexOf(order.data.value?.data.status ?? 'pending'))
</script>

<template>
  <NuxtLink to="/orders" class="back muted small">← คำสั่งซื้อทั้งหมด</NuxtLink>
  <h1>คำสั่งซื้อ #{{ id }}</h1>
  <ApiState :pending="order.pending.value" :error="order.error.value" :endpoint="`GET /api/orders/${id}`" skeleton="rows" :placeholder="order.placeholder.value">
    <div v-if="order.data.value" class="card">
      <p>
        <span class="badge" :class="`status-${order.data.value.data.status}`">{{ ORDER_STATUS_LABEL[order.data.value.data.status] }}</span>
        <span class="muted small"> · {{ formatDate(order.data.value.data.created_at) }}</span>
      </p>
      <ol v-if="order.data.value.data.status !== 'cancelled'" class="steps">
        <li v-for="(s, i) in STEPS" :key="s" :class="{ done: i <= stepIndex, now: i === stepIndex }">
          <span class="dot">{{ i < stepIndex ? '✓' : i + 1 }}</span>{{ ORDER_STATUS_LABEL[s] }}
        </li>
      </ol>
      <p v-else class="notice notice-muted">คำสั่งซื้อนี้ถูกยกเลิกแล้ว</p>
      <table class="table">
        <thead><tr><th>สินค้า</th><th class="num hide-sm">ราคา</th><th class="num">จำนวน</th><th class="num">รวม</th></tr></thead>
        <tbody>
          <tr v-for="item in order.data.value.data.items" :key="item.product_id">
            <td>{{ item.product_name }}</td>
            <td class="num hide-sm">{{ formatBaht(item.price_satang) }}</td>
            <td class="num">{{ item.quantity }}</td>
            <td class="num">{{ formatBaht(item.price_satang * item.quantity) }}</td>
          </tr>
        </tbody>
      </table>
      <p class="total"><strong>ยอดรวม {{ formatBaht(order.data.value.data.total_satang) }}</strong></p>
    </div>
  </ApiState>
</template>
