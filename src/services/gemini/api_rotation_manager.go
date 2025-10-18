package geminiServices

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// APIRotationManager gerencia múltiplas APIs do Gemini com rotação inteligente
type APIRotationManager struct {
	apis            map[string]*APIInfo
	usageStats      map[string]*UsageStats
	failedAPIs      map[string]bool
	mu              sync.RWMutex
	cooldownPeriod  time.Duration
	maxRequestsPerAPI int
	requestWindow   time.Duration
}

// APIInfo contém informações sobre uma API
type APIInfo struct {
	Key         string
	Source      string
	Priority    int
	Model       string
	IsActive    bool
	LastUsed    time.Time
	RequestCount int
	ErrorCount  int
	LastError   *time.Time
}

// UsageStats mantém estatísticas de uso de uma API
type UsageStats struct {
	Requests []time.Time
	Errors   []ErrorRecord
	LastReset time.Time
}

// ErrorRecord registra um erro com timestamp
type ErrorRecord struct {
	Timestamp time.Time
	Error     string
}

// APIResponse representa a resposta da API
type APIResponse struct {
	Content  string
	APIUsed  string
	Tokens   int
	Error    error
}

// Nova instância global do gerenciador
var apiManager *APIRotationManager
var once sync.Once

// GetAPIManager retorna a instância singleton do gerenciador
func GetAPIManager() *APIRotationManager {
	once.Do(func() {
		apiManager = NewAPIRotationManager()
	})
	return apiManager
}

// NewAPIRotationManager cria uma nova instância do gerenciador
func NewAPIRotationManager() *APIRotationManager {
	manager := &APIRotationManager{
		apis:             make(map[string]*APIInfo),
		usageStats:       make(map[string]*UsageStats),
		failedAPIs:       make(map[string]bool),
		cooldownPeriod:   5 * time.Minute,
		maxRequestsPerAPI: 50,
		requestWindow:    1 * time.Hour,
	}

	manager.initializeAPIs()
	manager.startCleanupInterval()

	return manager
}

// initializeAPIs inicializa as APIs disponíveis
func (arm *APIRotationManager) initializeAPIs() {
	arm.mu.Lock()
	defer arm.mu.Unlock()

	// 1. Chave via variável de ambiente (prioridade máxima)
	if envKey := os.Getenv("GEMINI_APIKEY"); envKey != "" {
		arm.apis["api_env"] = &APIInfo{
			Key:         envKey,
			Source:      "ENV",
			Priority:    1,
			Model:       "gemini-pro",
			IsActive:    true,
			LastUsed:    time.Time{},
			RequestCount: 0,
			ErrorCount:  0,
		}
		arm.usageStats["api_env"] = &UsageStats{
			Requests:  []time.Time{},
			Errors:    []ErrorRecord{},
			LastReset: time.Now(),
		}
		log.Println("[API-MANAGER] ✅ Chave do Gemini detectada via GEMINI_APIKEY")
	}

	// 2. Chaves manuais (backup)
	manualKeys := []string{
		"AIzaSyA4YRvSqDi6hLRHdwLFxA3W7TJ3nzO2vfU",
		"AIzaSyDpjB5s7E65J3YbGyGJsRe7O-THDsbjUlc",
		"AIzaSyCOtn8kHpnn7v-8OV2u4ZI0He5JHo38nyk",
		"AIzaSyAHmd4cv9LMZksm31wCgJQALi-odF2PqxI",
		"AIzaSyCuN1mF9CRArQjq_pw12jjYMlQkuQPkg5g",
		"AIzaSyBfA622Eyd4BhE9rEcxkmBF-cBl3kaN_Vw",
	}

	for i, key := range manualKeys {
		if key != "" && !strings.Contains(key, "QvQvQvQvQvQvQvQvQvQvQvQvQvQvQvQvQ") {
			apiID := fmt.Sprintf("api_manual_%d", i)
			arm.apis[apiID] = &APIInfo{
				Key:         key,
				Source:      "MANUAL",
				Priority:    2,
				Model:       "gemini-pro",
				IsActive:    true,
				LastUsed:    time.Time{},
				RequestCount: 0,
				ErrorCount:  0,
			}
			arm.usageStats[apiID] = &UsageStats{
				Requests:  []time.Time{},
				Errors:    []ErrorRecord{},
				LastReset: time.Now(),
			}
		}
	}

	envCount := 0
	manualCount := 0
	for _, api := range arm.apis {
		if api.Source == "ENV" {
			envCount++
		} else if api.Source == "MANUAL" {
			manualCount++
		}
	}

	log.Printf("[API-MANAGER] 🔄 Sistema configurado: %d via ENV + %d manuais", envCount, manualCount)
	log.Printf("[API-MANAGER] ✅ Sistema Gemini inicializado com %d APIs", len(arm.apis))
}

// getBestAPI retorna a melhor API disponível
func (arm *APIRotationManager) getBestAPI() string {
	arm.mu.RLock()
	defer arm.mu.RUnlock()

	now := time.Now()
	var availableAPIs []string

	for id, api := range arm.apis {
		if !arm.failedAPIs[id] && 
		   (api.LastError == nil || now.Sub(*api.LastError) > arm.cooldownPeriod) &&
		   arm.getRequestCount(id) < arm.maxRequestsPerAPI {
			availableAPIs = append(availableAPIs, id)
		}
	}

	if len(availableAPIs) == 0 {
		// Se não há APIs disponíveis, resetar falhas e tentar novamente
		arm.resetFailedAPIs()
		return arm.getBestAPI()
	}

	// Ordenar por prioridade, depois por menos erros, depois por mais recentemente usada
	bestAPI := availableAPIs[0]
	for _, id := range availableAPIs[1:] {
		api := arm.apis[id]
		bestAPIData := arm.apis[bestAPI]
		
		// 1. PRIORIDADE: ENV primeiro, depois MANUAL
		if api.Priority < bestAPIData.Priority {
			bestAPI = id
			continue
		}
		
		// 2. Menos erros
		if api.ErrorCount < bestAPIData.ErrorCount {
			bestAPI = id
			continue
		}
		
		// 3. Mais recentemente usada
		if api.LastUsed.After(bestAPIData.LastUsed) {
			bestAPI = id
		}
	}

	return bestAPI
}

// makeRequest faz uma requisição usando a melhor API disponível
func (arm *APIRotationManager) makeRequest(input string, history []*genai.Content) (*Response, error) {
	apiID := arm.getBestAPI()
	if apiID == "" {
		return nil, fmt.Errorf("nenhuma API disponível no momento")
	}

	api := arm.apis[apiID]
	if api == nil {
		return nil, fmt.Errorf("API %s não encontrada", apiID)
	}

	// Fazer a requisição usando a API selecionada
	response, err := arm.callGeminiAPI(apiID, api.Key, input, history)
	
	if err != nil {
		arm.recordError(apiID, err)
		
		// Se é erro de rate limit, tentar próxima API
		if arm.isRateLimitError(err) {
			return arm.makeRequest(input, history)
		}
		
		return nil, err
	}

	arm.recordSuccess(apiID)
	return response, nil
}

// callGeminiAPI faz a chamada real para a API do Gemini
func (arm *APIRotationManager) callGeminiAPI(apiID, apiKey, input string, history []*genai.Content) (*Response, error) {
	ctx := context.Background()
	
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, err
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-pro")
	model.SafetySettings = safetySettings
	cs := model.StartChat()
	cs.History = history

	parts := []genai.Part{}

	for _, part := range promptParts {
		parts = append(parts, genai.Text(part))
	}

	parts = append(parts, genai.Text("input: "+input))
	parts = append(parts, genai.Text("output: "))

	resp, err := cs.SendMessage(ctx, parts...)
	if err != nil {
		return nil, err
	}

	if len(resp.Candidates) == 0 {
		return nil, fmt.Errorf("no candidates found")
	}

	firstCandidate := resp.Candidates[0]
	if len(firstCandidate.Content.Parts) == 0 {
		return nil, fmt.Errorf("no parts found")
	}

	str := resp.Candidates[0].Content.Parts
	var message string

	for _, part := range str {
		message += fmt.Sprintf("%v", part)
	}
	message = strings.ReplaceAll(message, "```json", "")
	message = strings.ReplaceAll(message, "```JSON", "")
	message = strings.ReplaceAll(message, "```", "")
	message = strings.TrimSpace(message)
	
	var response response
	err = json.Unmarshal([]byte(message), &response)
	if err != nil {
		return nil, err
	}

	log.Printf("[API-MANAGER] ✅ Requisição bem-sucedida usando API %s", apiID)
	
	var res Response
	if response.Message != nil {
		res.Message = *response.Message
	}
	if response.Query != nil {
		res.Query = *response.Query
	}
	if response.Command != nil {
		res.Command = *response.Command
	}
	if response.SendInAudio != nil {
		res.SendInAudio = *response.SendInAudio
	}

	return &res, nil
}

// recordSuccess registra uma requisição bem-sucedida
func (arm *APIRotationManager) recordSuccess(apiID string) {
	arm.mu.Lock()
	defer arm.mu.Unlock()

	if api, exists := arm.apis[apiID]; exists {
		api.LastUsed = time.Now()
		api.RequestCount++
	}

	if stats, exists := arm.usageStats[apiID]; exists {
		stats.Requests = append(stats.Requests, time.Now())
	}
}

// recordError registra um erro
func (arm *APIRotationManager) recordError(apiID string, err error) {
	arm.mu.Lock()
	defer arm.mu.Unlock()

	if api, exists := arm.apis[apiID]; exists {
		api.ErrorCount++
		now := time.Now()
		api.LastError = &now
	}

	if stats, exists := arm.usageStats[apiID]; exists {
		stats.Errors = append(stats.Errors, ErrorRecord{
			Timestamp: time.Now(),
			Error:     err.Error(),
		})
	}

	log.Printf("[API-MANAGER] ❌ Erro com API %s: %s", apiID, err.Error())
}

// markAPIFailed marca uma API como falhada
func (arm *APIRotationManager) markAPIFailed(apiID string) {
	arm.mu.Lock()
	defer arm.mu.Unlock()
	
	arm.failedAPIs[apiID] = true
	log.Printf("[API-MANAGER] API %s marcada como falhada", apiID)
}

// isRateLimitError verifica se o erro é relacionado a rate limit
func (arm *APIRotationManager) isRateLimitError(err error) bool {
	errorMsg := strings.ToLower(err.Error())
	rateLimitKeywords := []string{
		"rate limit",
		"quota exceeded",
		"too many requests",
		"429",
		"limit exceeded",
		"resource exhausted",
	}
	
	for _, keyword := range rateLimitKeywords {
		if strings.Contains(errorMsg, keyword) {
			return true
		}
	}
	return false
}

// resetFailedAPIs remove APIs do cooldown se já passou o tempo
func (arm *APIRotationManager) resetFailedAPIs() {
	arm.mu.Lock()
	defer arm.mu.Unlock()

	now := time.Now()
	for id, api := range arm.apis {
		if arm.failedAPIs[id] && 
		   api.LastError != nil && 
		   now.Sub(*api.LastError) > arm.cooldownPeriod {
			delete(arm.failedAPIs, id)
			log.Printf("[API-MANAGER] API %s removida do cooldown", id)
		}
	}
}

// getRequestCount retorna o número de requisições na janela de tempo
func (arm *APIRotationManager) getRequestCount(apiID string) int {
	now := time.Now()
	stats, exists := arm.usageStats[apiID]
	if !exists {
		return 0
	}

	count := 0
	for _, timestamp := range stats.Requests {
		if now.Sub(timestamp) < arm.requestWindow {
			count++
		}
	}
	return count
}

// startCleanupInterval inicia a limpeza periódica das estatísticas
func (arm *APIRotationManager) startCleanupInterval() {
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		
		for range ticker.C {
			arm.cleanupUsageStats()
		}
	}()
}

// cleanupUsageStats remove estatísticas antigas
func (arm *APIRotationManager) cleanupUsageStats() {
	arm.mu.Lock()
	defer arm.mu.Unlock()

	now := time.Now()
	for apiID, stats := range arm.usageStats {
		// Limpar requisições antigas
		var validRequests []time.Time
		for _, timestamp := range stats.Requests {
			if now.Sub(timestamp) < arm.requestWindow {
				validRequests = append(validRequests, timestamp)
			}
		}
		stats.Requests = validRequests

		// Limpar erros antigos
		var validErrors []ErrorRecord
		for _, errorRecord := range stats.Errors {
			if now.Sub(errorRecord.Timestamp) < arm.requestWindow {
				validErrors = append(validErrors, errorRecord)
			}
		}
		stats.Errors = validErrors
	}
}

// getStatus retorna o status atual do sistema
func (arm *APIRotationManager) getStatus() map[string]interface{} {
	arm.mu.RLock()
	defer arm.mu.RUnlock()

	now := time.Now()
	totalAPIs := len(arm.apis)
	
	var activeAPIs []string
	var envAPIs, manualAPIs int
	var failedAPIs, cooldownAPIs int

	for id, api := range arm.apis {
		if !arm.failedAPIs[id] && 
		   (api.LastError == nil || now.Sub(*api.LastError) > arm.cooldownPeriod) &&
		   arm.getRequestCount(id) < arm.maxRequestsPerAPI {
			activeAPIs = append(activeAPIs, id)
			
			if api.Source == "ENV" {
				envAPIs++
			} else if api.Source == "MANUAL" {
				manualAPIs++
			}
		} else {
			if arm.failedAPIs[id] {
				failedAPIs++
			} else if api.LastError != nil && now.Sub(*api.LastError) <= arm.cooldownPeriod {
				cooldownAPIs++
			}
		}
	}

	currentAPI := arm.getBestAPI()
	var currentAPISource string
	if currentAPI != "" {
		if api, exists := arm.apis[currentAPI]; exists {
			currentAPISource = api.Source
		}
	}

	return map[string]interface{}{
		"totalAPIs":      totalAPIs,
		"activeAPIs":     len(activeAPIs),
		"envAPIs":        envAPIs,
		"manualAPIs":     manualAPIs,
		"currentAPI":     currentAPI,
		"currentAPISource": currentAPISource,
		"failedAPIs":     failedAPIs,
		"cooldownAPIs":   cooldownAPIs,
	}
}
