<script setup lang="ts">
// คำสั่งซื้อของฉัน (ต้อง login)
//   เส้น 13: GET /api/orders
import { ORDER_STATUS_LABEL, type List, type Order } from '~/composables/types'
import { PH_ORDERS } from '~/composables/placeholders'

const { request } = useApi()
const orders = useApiData(() => request<List<Order>>('/api/orders'), [], () => ({ data: PH_ORDERS }))
</script>

<template>
  <h1>คำสั่งซื้อของฉัน</h1>
  <ApiState
    :pending="orders.pending.value"
    :error="orders.error.value"
    :empty="!orders.data.value?.data.length"
    endpoint="GET /api/orders"
    :placeholder="orders.placeholder.value"
    skeleton="rows"
    empty-text="ยังไม่มีคำสั่งซื้อ"
  >
    <div class="card">
      <table class="table">
        <thead><tr><th>เลขที่</th><th>วันที่</th><th>สถานะ</th><th class="num">ยอดรวม</th></tr></thead>
        <tbody>
          <tr v-for="o in orders.data.value?.data" :key="o.id">
            <td><NuxtLink :to="`/orders/${o.id}`">#{{ o.id }}</NuxtLink></td>
            <td>{{ formatDate(o.created_at) }}</td>
            <td><span class="badge" :class="`status-${o.status}`">{{ ORDER_STATUS_LABEL[o.status] }}</span></td>
            <td class="num">{{ formatBaht(o.total_satang) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </ApiState>
</template>
