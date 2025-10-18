# 🟦 Deploy da Bella Bot no Square Cloud

## ✅ **Arquivos Criados para Square Cloud**

### 📋 **Arquivos de Configuração**

**1. `squarecloud.conf` ✅**
```ini
[APPLICATION]
DISPLAY_NAME=Bella Bot
MAIN=main.go
VERSION=latest
RAM=512
```

**2. `squarecloud.json` ✅**
```json
{
  "name": "Bella Bot",
  "main": "main.go",
  "version": "1.0.0",
  "runtime": "go",
  "build": {
    "commands": [
      "go mod download",
      "cd nodejs && npm install",
      "cd ../python && pip install -r requirements.txt",
      "go build -o bella-bot main.go"
    ]
  },
  "start": {
    "command": "./bella-bot"
  }
}
```

**3. `Dockerfile` ✅**
- Configurado para Square Cloud
- Multi-stage build otimizado
- Todas as dependências incluídas

## 🚀 **Como Fazer Deploy**

### **1. Preparar o Repositório**
```bash
# Fazer commit dos arquivos
git add .
git commit -m "Add Square Cloud configuration"
git push origin main
```

### **2. Conectar no Square Cloud**
1. Acesse [squarecloud.app](https://squarecloud.app)
2. Faça login com GitHub
3. Clique em "Deploy Application"
4. Selecione seu repositório

### **3. Configurar Variáveis de Ambiente**
No dashboard do Square Cloud:
```env
GEMINI_APIKEY=sua_chave_do_gemini
PHONE_NUMBER=553298837356
PORT=8080
```

### **4. Configurações do App**
- **RAM**: 512MB (mínimo) ou 1GB (recomendado)
- **Runtime**: Go
- **Build**: Automático (detecta Dockerfile)

## 📊 **Processo de Deploy**

### **Build Automático:**
```
[BUILD] Installing Go dependencies...
[BUILD] Installing Node.js dependencies...
[BUILD] Installing Python dependencies...
[BUILD] Building application...
[BUILD] Build completed successfully
```

### **Execução:**
```
🚀 Inicializando Bella Bot...
☁️ Executando no Square Cloud
✅ GEMINI_APIKEY: AIzaSyA4YR...
✅ PHONE_NUMBER: 553298837356
🤖 Inicializando sistema de APIs do Gemini...
[API-MANAGER] ✅ Sistema Gemini inicializado com 7 APIs
📱 Conectando ao WhatsApp...
```

## 🎯 **Comandos Disponíveis**

### **Comandos da Bella:**
- `/analyze` - Analisa imagens
- `/apistatus` - Status das APIs

### **Comandos Originais:**
- `/play` - Baixar músicas
- `/ytmp3`, `/ytmp4` - YouTube
- `/instagram`, `/twitter`, `/tiktok` - Redes sociais
- `/sticker`, `/sticker2` - Stickers
- `/shazam` - Identificar música
- `/tts` - Texto para voz

## 🔧 **Configurações Recomendadas**

### **Plano Básico:**
- **RAM**: 512MB
- **CPU**: 0.5 vCPU
- **Storage**: 1GB
- **Custo**: Gratuito/Barato

### **Plano Pro:**
- **RAM**: 1GB
- **CPU**: 1 vCPU
- **Storage**: 5GB
- **Custo**: R$ 5-10/mês

## ✅ **Benefícios do Square Cloud**

- ✅ **Deploy automático** via GitHub
- ✅ **Build otimizado** com Docker
- **Dependências** instaladas automaticamente
- ✅ **Restart automático** em falhas
- ✅ **Logs em tempo real**
- ✅ **Monitoramento** completo
- ✅ **Preço acessível**

## 🎉 **Resultado Final**

Após o deploy, você terá:
- ✅ Bella Bot funcionando 24/7
- ✅ Sistema de rotação de APIs ativo
- ✅ Análise de imagens disponível
- ✅ Todos os comandos funcionando
- ✅ Monitoramento completo
- ✅ Restart automático em falhas

## 📱 **Como Usar**

**No WhatsApp:**
- **Chats privados**: Envie mensagens diretamente
- **Grupos**: Digite "Bella," antes da mensagem
- **Comandos**: Use `/comando`

**Exemplos:**
```
Usuário: "oi bella"
Bella: "Oi, e daí?"

Usuário: "bella, baixa essa música"
Bella: "Qual música, burro? Manda o nome ou link aí."
```

---

**🎯 Está tudo pronto para deploy no Square Cloud!** 🟦🚀
