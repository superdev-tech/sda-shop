<script setup lang="ts">
// โปรไฟล์ของฉัน
//   เส้น 7: GET /api/me  (ต้อง login)
import type { AuthUser } from '~/composables/useAuth'
import type { One } from '~/composables/types'
import { PH_ME } from '~/composables/placeholders'

const { request } = useApi()
const me = useApiData(() => request<One<AuthUser>>('/api/me'), [], () => ({ data: PH_ME }))
</script>

<template>
  <h1>โปรไฟล์ของฉัน</h1>
  <ApiState :pending="me.pending.value" :error="me.error.value" endpoint="GET /api/me" skeleton="fields" :placeholder="me.placeholder.value">
    <div v-if="me.data.value" class="card profile">
      <span class="avatar">{{ me.data.value.data.name.slice(0, 1) }}</span>
      <div>
        <h2>{{ me.data.value.data.name }}</h2>
        <p class="muted">{{ me.data.value.data.email }}</p>
        <span class="badge" :class="me.data.value.data.role === 'admin' ? 'status-shipped' : 'status-completed'">
          {{ me.data.value.data.role === 'admin' ? 'ผู้ดูแลร้าน' : 'ลูกค้า' }}
        </span>
      </div>
      <NuxtLink to="/orders" class="btn btn-ghost">คำสั่งซื้อของฉัน</NuxtLink>
    </div>
  </ApiState>
</template>
