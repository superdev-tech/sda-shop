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

  runtimeConfig: {
    public: {
      // เปลี่ยนได้ด้วย env NUXT_PUBLIC_API_BASE (ใช้ตอนที่ backend ไม่ได้อยู่ที่ localhost:8080)
      apiBase: 'http://localhost:8080',
    },
  },
})
