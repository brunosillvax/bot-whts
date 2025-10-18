package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
	loader "tomoribot-geminiai-version/src/main"
	geminiServices "tomoribot-geminiai-version/src/services/gemini"
	"tomoribot-geminiai-version/src/utils"

	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("🚀 Inicializando Bella Bot...")
	
	// Carregar variáveis de ambiente (opcional no Railway)
	err := godotenv.Load()
	if err != nil {
		fmt.Println("⚠️ Arquivo .env não encontrado, usando variáveis de ambiente do Railway")
	}
	
	// Configurar timezone
	time.Local, _ = time.LoadLocation("America/Sao_Paulo")
	
	// Verificar se estamos no Railway
	if os.Getenv("RAILWAY_ENVIRONMENT") != "" {
		fmt.Println("☁️ Executando no Railway Cloud")
	} else {
		fmt.Println("💻 Executando localmente")
		utils.ClearCache()
	}
	
	// Criar diretórios necessários
	utils.CheckPathDb()
	
	// Verificar variáveis obrigatórias
	geminiKey := os.Getenv("GEMINI_APIKEY")
	phoneNumber := os.Getenv("PHONE_NUMBER")
	
	if geminiKey == "" {
		fmt.Println("❌ ERRO: GEMINI_APIKEY não configurada!")
		panic("Variável GEMINI_APIKEY é obrigatória")
	}
	
	if phoneNumber == "" {
		fmt.Println("❌ ERRO: PHONE_NUMBER não configurado!")
		panic("Variável PHONE_NUMBER é obrigatória")
	}
	
	fmt.Printf("✅ GEMINI_APIKEY: %s...\n", geminiKey[:10])
	fmt.Printf("✅ PHONE_NUMBER: %s\n", phoneNumber)

	// Inicializar e mostrar status do sistema de APIs do Gemini
	fmt.Println("🤖 Inicializando sistema de APIs do Gemini...")
	geminiServices.LogAPISystemStatus()

	// Iniciar conexão WhatsApp
	fmt.Println("📱 Conectando ao WhatsApp...")
	loader.StartConnection(phoneNumber, nil)

	// Aguardar sinais de interrupção
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c

	fmt.Println("👋 Bella Bot finalizando...")
}
