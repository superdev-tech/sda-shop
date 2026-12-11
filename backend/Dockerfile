# Dockerfile ของ backend (คลิป 7.3) แบบ multi-stage build
# สร้าง image จากโฟลเดอร์ backend:  docker build -t sda-shop-api ./backend
# รัน:  docker run --rm -p 8080:8080 --env-file .env sda-shop-api

# ---- ชั้นที่ 1: build ----
# ใช้ image ที่มี Go ครบ คอมไพล์ให้ได้ไฟล์ binary ไฟล์เดียว
FROM golang:1.25-alpine AS build
WORKDIR /src

# โหลด dependency ก่อน ถ้า go.mod/go.sum ไม่เปลี่ยน Docker ใช้ cache ชั้นนี้ซ้ำ build ครั้งถัดไปเร็วขึ้น
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO_ENABLED=0 ได้ binary ที่ไม่พึ่ง library ของเครื่อง ไปวางบน image เล็ก ๆ ได้เลย
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# ---- ชั้นที่ 2: run ----
# เอาแค่ binary มาวางบน image เล็กที่สุด ไม่มี Go ไม่มี shell มีแค่ใบรับรอง TLS (ใช้ต่อ Supabase)
# ขนาด image จึงเหลือไม่กี่ MB และมีของให้โจมตีน้อย
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api

# ค่าตั้งต้น ส่วน DATABASE_URL, JWT_SECRET, FRONTEND_ORIGIN ใส่ตอนรันหรือบนแพลตฟอร์มที่ deploy
ENV PORT=8080
EXPOSE 8080

# รันเป็น user ธรรมดา (nonroot) ไม่ใช่ root
USER nonroot:nonroot

# ใช้รูปแบบ ["..."] ให้โปรแกรมเป็น process หลัก (PID 1) จึงได้รับ SIGTERM จาก docker stop โดยตรง
# graceful shutdown ใน main.go ถึงทำงานได้
ENTRYPOINT ["/api"]
