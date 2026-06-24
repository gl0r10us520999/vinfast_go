# Stage 1: Build file chạy (Binary) từ môi trường Golang
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Copy các file quản lý thư viện trước để cache mã nguồn
COPY go.mod go.sum ./
RUN go mod download

# Copy toàn bộ code vào container
COPY . .

# Biên dịch ứng dụng Go thành file chạy duy nhất đặt tên là 'main'
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/server/main.go

# Stage 2: Tạo môi trường chạy siêu nhẹ (chỉ vài chục MB thay vì cả GB)
FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy file chạy từ Stage 1 sang
COPY --from=builder /app/main .

# Ghi chú quan trọng: Nếu ứng dụng cần đọc thư mục 'web' khi chạy, ta copy qua luôn
COPY --from=builder /app/web ./web

# Mở cổng cho container (Thay đổi cổng này nếu code chạy cổng khác, tạm thời để 8080)
EXPOSE 8080

# Lệnh kích hoạt ứng dụng
CMD ["./main"]