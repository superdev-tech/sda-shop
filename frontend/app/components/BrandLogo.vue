<script setup lang="ts">
// โลโก้ร้าน: แถบเฉียงสี่เส้น (เขียวสองเฉด เทาสองเฉด) วาดตามไฟล์โลโก้ + ชื่อ SDA Shop
defineProps<{ size?: number; noText?: boolean }>()
</script>

<template>
  <span class="logo" :style="{ '--logo': `${size ?? 32}px` }">
    <svg class="logo-mark" viewBox="0 0 512 512" aria-hidden="true">
      <g fill="none" stroke-linecap="round" stroke-width="122">
        <path d="M212 80 68 300" stroke="#3de673" />
        <path d="M238 212 98 405" stroke="#36bf5f" />
        <path d="M402 80 262 300" stroke="#cbcbcb" />
        <path d="M428 212 290 405" stroke="#555555" />
      </g>
    </svg>
    <span v-if="!noText" class="logo-text">SDA <b>Shop</b></span>
  </span>
</template>
