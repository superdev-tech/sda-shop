// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  devtools: { enabled: false },

  // ปิด SSR ให้หน้าเว็บเรียก API จากเบราว์เซอร์โดยตรง
  // ผู้เรียนจึงเห็นทุก request (และ 404) ใน Network tab ของ DevTools
  ssr: false,

  css: ['~/assets/main.css'],

  app: {
    head: {
      htmlAttrs: { lang: 'th' },
      title: 'SDA Shop',
      meta: [{ name: 'viewport', content: 'width=device-width, initial-scale=1' }],
      // ฟอนต์ Kanit ตามแบบของทีมออกแบบ (ถ้าโหลดไม่ได้จะใช้ฟอนต์ของเครื่องแทน)
      link: [
        { rel: 'preconnect', href: 'https://fonts.googleapis.com' },
        { rel: 'preconnect', href: 'https://fonts.gstatic.com', crossorigin: '' },
        { rel: 'stylesheet', href: 'https://fonts.googleapis.com/css2?family=Kanit:ital,wght@0,300;0,400;0,500;0,600;1,700&display=swap' },
      ],
    },
  },

  // คลิป 7.5: บน production หน้าเว็บกับ API อยู่โดเมนเดียวกัน (ไม่ต้องตั้ง CORS)
  // ตั้ง API_PROXY_TARGET เป็น URL ของ backend ตอน build แล้ว /api/** จะถูกส่งต่อไปที่ backend
  // ทั้งบนเครื่องและบน Vercel ตัวที่ส่งต่อคือ server ของ Nuxt (Nitro) ที่ build มาพร้อมหน้าเว็บ
  // ใช้คู่กับ NUXT_PUBLIC_API_BASE=/ ให้หน้าเว็บเรียก /api แบบ path เดียวกัน
  nitro: {
    routeRules: process.env.API_PROXY_TARGET
      ? { '/api/**': { proxy: `${process.env.API_PROXY_TARGET.replace(/\/$/, '')}/api/**` } }
      : {},
  },

  runtimeConfig: {
    public: {
      // เปลี่ยนได้ด้วย env NUXT_PUBLIC_API_BASE · บน production ตั้งเป็น / (เรียก /api ผ่าน proxy ข้างบน)
      apiBase: 'http://localhost:8080',
    },
  },
})
