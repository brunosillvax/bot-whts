package geminiServices

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// VisionRequest representa uma requisição de análise de imagem
type VisionRequest struct {
	ImageBase64 string
	Prompt      string
	PlayerData  *PlayerContext
}

// PlayerContext contém informações do jogador para contexto
type PlayerContext struct {
	Name       string
	WarPoints  int
	Warnings   int
	TowerLevel int
}

// VisionResponse representa a resposta da análise de imagem
type VisionResponse struct {
	Message     string `json:"message"`
	Query       string `json:"query"`
	Command     string `json:"command"`
	SendInAudio bool   `json:"sendInAudio"`
}

// ProcessImageWithGemini processa uma imagem usando o Gemini com visão
func ProcessImageWithGemini(imageBase64, prompt string, playerData *PlayerContext) (*VisionResponse, error) {
	log.Println("[VISION-SERVICE] Processando imagem com Gemini Vision")
	
	// Usar o sistema de rotação de APIs
	apiManager := GetAPIManager()
	
	// Preparar mensagens com contexto do jogador
	var dynamicMessages []string
	
	// Adicionar personalidade da Bella
	dynamicMessages = append(dynamicMessages, promptParts...)
	
	// Adicionar contexto do jogador se disponível
	if playerData != nil {
		contextMessage := fmt.Sprintf("[INFORMAÇÃO CONFIDENCIAL SOBRE O USUÁRIO ATUAL]: A pessoa com quem você está falando agora é '%s'. Status dele(a): %d pontos de guerra e %d advertências. FOQUE SUA RESPOSTA NELE(A). Use esses dados APENAS SE FOR RELEVANTE OU ENGRAÇADO para a conversa. Não é obrigatório mencionar os pontos/advertências. Varie o assunto para não ser repetitiva.", 
			playerData.Name, playerData.WarPoints, playerData.Warnings)
		dynamicMessages = append([]string{contextMessage}, dynamicMessages...)
	}
	
	// Fazer requisição com visão
	result, err := makeVisionRequest(imageBase64, prompt, dynamicMessages, apiManager)
	if err != nil {
		return nil, err
	}
	
	return processVisionResponse(result), nil
}

// makeVisionRequest faz a requisição de visão usando a melhor API disponível
func makeVisionRequest(imageBase64, prompt string, systemMessages []string, apiManager *APIRotationManager) (string, error) {
	apiID := apiManager.getBestAPI()
	if apiID == "" {
		return "", fmt.Errorf("nenhuma API disponível no momento")
	}

	api := apiManager.apis[apiID]
	if api == nil {
		return "", fmt.Errorf("API %s não encontrada", apiID)
	}

	ctx := context.Background()
	
	client, err := genai.NewClient(ctx, option.WithAPIKey(api.Key))
	if err != nil {
		return "", err
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-2.5-flash")
	model.SafetySettings = safetySettings

	// Converter mensagens do sistema para prompt
	let systemPrompt string
	for _, msg := range systemMessages {
		systemPrompt += msg + "\n\n"
	}

	fullPrompt := systemPrompt + prompt

	// Criar conteúdo com imagem
	parts := []genai.Part{
		genai.Text(fullPrompt),
		{
			InlineData: &genai.Blob{
				MIMEType: "image/jpeg",
				Data:     []byte(imageBase64),
			},
		},
	}

	result, err := model.GenerateContent(ctx, parts...)
	if err != nil {
		apiManager.recordError(apiID, err)
		
		// Se é erro de rate limit, tentar próxima API
		if apiManager.isRateLimitError(err) {
			return makeVisionRequest(imageBase64, prompt, systemMessages, apiManager)
		}
		
		return "", err
	}

	if len(result.Candidates) == 0 {
		return "", fmt.Errorf("no candidates found")
	}

	firstCandidate := result.Candidates[0]
	if len(firstCandidate.Content.Parts) == 0 {
		return "", fmt.Errorf("no parts found")
	}

	var responseText strings.Builder
	for _, part := range firstCandidate.Content.Parts {
		responseText.WriteString(fmt.Sprintf("%v", part))
	}

	apiManager.recordSuccess(apiID)
	log.Printf("[VISION-SERVICE] ✅ Processado com sucesso usando API %s", apiID)
	
	return responseText.String(), nil
}

// processVisionResponse processa a resposta da visão
func processVisionResponse(responseText string) *VisionResponse {
	// Limpar resposta
	responseText = strings.ReplaceAll(responseText, "```json", "")
	responseText = strings.ReplaceAll(responseText, "```JSON", "")
	responseText = strings.ReplaceAll(responseText, "```", "")
	responseText = strings.TrimSpace(responseText)

	var response VisionResponse
	err := json.Unmarshal([]byte(responseText), &response)
	if err != nil {
		// Se não conseguir fazer parse do JSON, criar resposta simples
		log.Printf("[VISION-SERVICE] Erro ao fazer parse da resposta JSON: %v", err)
		return &VisionResponse{
			Message:     responseText,
			Query:       responseText,
			Command:     "",
			SendInAudio: false,
		}
	}

	return &response
}

// GetPlayerContextFromClan obtém o contexto do jogador do sistema de clã
func GetPlayerContextFromClan(userID string) *PlayerContext {
	// Esta função seria implementada para integrar com o sistema de clã
	// Por enquanto, retorna nil para não quebrar o sistema
	return nil
}
