# Use uma imagem base do Go
FROM golang:1.22.3-alpine AS builder

# Instalar dependências para compilação
RUN apk add --no-cache gcc musl-dev

# Definir diretório de trabalho
WORKDIR /app

# Copiar go.mod e go.sum
COPY go.mod go.sum ./

# Baixar dependências
RUN go mod download

# Copiar código fonte
COPY . .

# Compilar a aplicação (sem dependências de áudio)
RUN CGO_ENABLED=0 go build -o bella-bot main.go

# Stage final
FROM alpine:latest

# Instalar dependências do sistema
RUN apk add --no-cache \
    python3 \
    py3-pip \
    nodejs \
    npm \
    ffmpeg

# Criar diretório de trabalho
WORKDIR /app

# Copiar binário compilado
COPY --from=builder /app/bella-bot .

# Copiar arquivos necessários
COPY nodejs/ ./nodejs/
COPY python/ ./python/
COPY public/ ./public/
COPY src/ ./src/

# Instalar dependências do Node.js
WORKDIR /app/nodejs
RUN npm install
WORKDIR /app

# Instalar dependências do Python
WORKDIR /app/python
RUN pip3 install --no-cache-dir -r requirements.txt
WORKDIR /app

# Criar diretórios necessários
RUN mkdir -p db assets/temp data

# Definir variáveis de ambiente
ENV PORT=8080
ENV GEMINI_APIKEY=""
ENV PHONE_NUMBER="5511999999999"

# Expor porta
EXPOSE 8080

# Comando de inicialização
CMD ["./bella-bot"]
