# Step 1: build the Go program
FROM golang:1.24-alpine AS build
WORKDIR /app/backend
COPY backend/ .
RUN go mod tidy && go build -o server .

# Step 2: a small image that only runs the program
FROM alpine:3.20
WORKDIR /app/backend
COPY --from=build /app/backend/server .
COPY *.html /app/
COPY css/ /app/css/
COPY js/ /app/js/
COPY database/ /app/database/
EXPOSE 8080
CMD ["./server"]
