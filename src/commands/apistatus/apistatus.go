package apistatus

import (
	"fmt"
	"strings"
	command_types "tomoribot-geminiai-version/src/commands/types"
	geminiServices "tomoribot-geminiai-version/src/services/gemini"
)

func Details() command_types.DetailsCommand {
	return command_types.DetailsCommand{
		Name:             "apistatus",
		Description:      "Mostra o status atual do sistema de APIs do Gemini",
		Category:         command_types.CategoryInfo,
		Permission:       command_types.PermissionAll,
		OnlyGroups:       false,
		OnlyPrivate:      false,
		BotRequiresAdmin: false,
		Alias:            []string{"status", "apis", "gemini-status"},
	}
}

func Execute(commandProps *command_types.CommandProps) {
	status := geminiServices.GetAPISystemStatus()
	
	var response strings.Builder
	response.WriteString("🤖 *Status do Sistema de APIs do Gemini*\n\n")
	
	// Informações gerais
	response.WriteString("📊 *Informações Gerais:*\n")
	response.WriteString(fmt.Sprintf("• Total de APIs: %v\n", status["totalAPIs"]))
	response.WriteString(fmt.Sprintf("• APIs Ativas: %v\n", status["activeAPIs"]))
	response.WriteString(fmt.Sprintf("• APIs via ENV: %v\n", status["envAPIs"]))
	response.WriteString(fmt.Sprintf("• APIs Manuais: %v\n\n", status["manualAPIs"]))
	
	// API atual
	response.WriteString("🎯 *API Atual:*\n")
	response.WriteString(fmt.Sprintf("• ID: %v\n", status["currentAPI"]))
	response.WriteString(fmt.Sprintf("• Fonte: %v\n\n", status["currentAPISource"]))
	
	// Status das APIs
	response.WriteString("⚠️ *Status das APIs:*\n")
	response.WriteString(fmt.Sprintf("• APIs com Falha: %v\n", status["failedAPIs"]))
	response.WriteString(fmt.Sprintf("• APIs em Cooldown: %v\n\n", status["cooldownAPIs"]))
	
	// Status geral
	if status["activeAPIs"].(int) > 0 {
		response.WriteString("✅ *Sistema funcionando normalmente*")
	} else {
		response.WriteString("❌ *Sistema com problemas - nenhuma API ativa*")
	}
	
	commandProps.Reply(response.String())
}
