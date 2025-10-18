# Sistema de Rotação de APIs - Gemini

## 📋 Visão Geral

O sistema de rotação de APIs do Gemini foi implementado para melhorar a confiabilidade e disponibilidade do bot, permitindo o uso de múltiplas chaves da API do Gemini com rotação inteligente e gerenciamento automático de falhas.

## 🔧 Funcionalidades

### ✅ Rotação Inteligente de APIs
- **Priorização**: APIs via variável de ambiente têm prioridade sobre chaves manuais
- **Balanceamento**: Distribui requisições entre APIs disponíveis
- **Fallback**: Automaticamente troca para próxima API em caso de falha

### ✅ Gerenciamento de Falhas
- **Cooldown**: APIs com falha ficam em cooldown por 5 minutos
- **Rate Limiting**: Limite de 50 requisições por hora por API
- **Recuperação**: APIs são automaticamente reativadas após cooldown

### ✅ Monitoramento
- **Logs detalhados**: Todas as operações são logadas
- **Status em tempo real**: Comando `/apistatus` para verificar status
- **Estatísticas**: Contagem de requisições, erros e APIs ativas

## 🚀 Como Usar

### 1. Configuração Básica

O sistema funciona automaticamente com a chave existente no `.env`:

```env
GEMINI_APIKEY=SUA_CHAVE_PRINCIPAL
```

### 2. Chaves Adicionais

Para adicionar mais chaves, edite o arquivo `src/services/gemini/api_rotation_manager.go`:

```go
manualKeys := []string{
    "AIzaSyA4YRvSqDi6hLRHdwLFxA3W7TJ3nzO2vfU", // Sua chave
    "AIzaSyDpjB5s7E65J3YbGyGJsRe7O-THDsbjUlc", // Chave adicional 1
    "AIzaSyCOtn8kHpnn7v-8OV2u4ZI0He5JHo38nyk", // Chave adicional 2
    // Adicione mais chaves aqui
}
```

### 3. Verificar Status

Use o comando no WhatsApp:
```
/apistatus
```
ou
```
/status
```
ou
```
/apis
```

## 📊 Status do Sistema

### Informações Exibidas:
- **Total de APIs**: Número total de chaves configuradas
- **APIs Ativas**: APIs disponíveis para uso
- **APIs via ENV**: Chaves carregadas do arquivo .env
- **APIs Manuais**: Chaves hardcoded no código
- **API Atual**: Qual API está sendo usada no momento
- **APIs com Falha**: APIs temporariamente indisponíveis
- **APIs em Cooldown**: APIs aguardando recuperação

## 🔄 Como Funciona

### 1. Inicialização
- Sistema carrega chave do `.env` (prioridade 1)
- Carrega chaves manuais (prioridade 2)
- Inicializa estatísticas de uso

### 2. Seleção de API
- Verifica APIs disponíveis (não falhadas, não em cooldown, dentro do limite)
- Ordena por prioridade, depois por menos erros
- Seleciona a melhor API disponível

### 3. Gerenciamento de Falhas
- Detecta erros de rate limit automaticamente
- Marca APIs com falha para cooldown
- Tenta próxima API automaticamente

### 4. Limpeza Automática
- Remove estatísticas antigas a cada 5 minutos
- Reativa APIs após período de cooldown
- Mantém histórico de uso atualizado

## 📈 Benefícios

### ✅ Maior Confiabilidade
- Redundância com múltiplas APIs
- Recuperação automática de falhas
- Menos downtime do bot

### ✅ Melhor Performance
- Distribuição de carga entre APIs
- Evita rate limiting excessivo
- Otimização automática de uso

### ✅ Monitoramento Completo
- Visibilidade total do sistema
- Logs detalhados para debugging
- Comando de status integrado

## 🛠️ Configurações Avançadas

### Ajustar Cooldown
```go
cooldownPeriod: 5 * time.Minute // Padrão: 5 minutos
```

### Ajustar Rate Limit
```go
maxRequestsPerAPI: 50 // Padrão: 50 requisições por hora
```

### Ajustar Janela de Tempo
```go
requestWindow: 1 * time.Hour // Padrão: 1 hora
```

## 📝 Logs

O sistema gera logs detalhados:

```
[API-MANAGER] ✅ Chave do Gemini detectada via GEMINI_APIKEY
[API-MANAGER] 🔄 Sistema configurado: 1 via ENV + 6 manuais
[API-MANAGER] ✅ Sistema Gemini inicializado com 7 APIs
[API-MANAGER] ✅ Requisição bem-sucedida usando API api_env
[API-MANAGER] ❌ Erro com API api_manual_0: rate limit exceeded
[API-MANAGER] API api_manual_0 marcada como falhada
[API-MANAGER] API api_manual_0 removida do cooldown
```

## 🔧 Troubleshooting

### Problema: Nenhuma API disponível
**Solução**: Verificar se as chaves estão válidas e não excederam o rate limit

### Problema: APIs ficam em cooldown
**Solução**: Reduzir o número de requisições ou adicionar mais chaves

### Problema: Bot não responde
**Solução**: Usar `/apistatus` para verificar status das APIs

## 📚 Arquivos Modificados

- `src/services/gemini/api_rotation_manager.go` - Sistema principal
- `src/services/gemini/gemini.go` - Integração com sistema existente
- `src/commands/apistatus/apistatus.go` - Comando de status
- `src/commands/commands.go` - Registro do comando
- `main.go` - Logs de inicialização

## 🎯 Próximos Passos

1. **Monitoramento**: Adicionar métricas de performance
2. **Alertas**: Notificações quando APIs falham
3. **Dashboard**: Interface web para monitoramento
4. **Auto-scaling**: Adicionar/remover APIs dinamicamente
