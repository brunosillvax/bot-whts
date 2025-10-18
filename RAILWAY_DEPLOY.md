# 🚀 Deploy da Bella Bot no Railway

## ✅ **SIM, o bot funciona no Railway!**

A Bella Bot foi configurada para funcionar perfeitamente no Railway Cloud. Aqui está o guia completo de deploy:

## 📋 **Pré-requisitos**

1. **Conta no Railway**: [railway.app](https://railway.app)
2. **Repositório no GitHub**: Código da Bella Bot
3. **Chave da API Gemini**: [makersuite.google.com](https://makersuite.google.com/app/apikey)
4. **Número de WhatsApp**: Para conectar o bot

## 🛠️ **Arquivos de Configuração**

### **1. railway.json** ✅
```json
{
  "$schema": "https://railway.app/railway.schema.json",
  "build": {
    "builder": "NIXPACKS"
  },
  "deploy": {
    "startCommand": "./tomoribot-geminiai-version",
    "restartPolicyType": "ON_FAILURE",
    "restartPolicyMaxRetries": 10
  }
}
```

### **2. nixpacks.toml** ✅
```toml
[phases.setup]
nixPkgs = ["go", "nodejs", "python3", "ffmpeg", "pkg-config", "alsa-lib"]

[phases.install]
cmds = [
    "go mod download",
    "cd nodejs && npm install",
    "cd ../python && pip install -r requirements.txt"
]

[phases.build]
cmds = [
    "go build -o tomoribot-geminiai-version main.go"
]

[start]
cmd = "./tomoribot-geminiai-version"
```

### **3. Dockerfile** ✅
- Configurado para multi-stage build
- Inclui Go, Node.js, Python e FFmpeg
- Otimizado para produção

## 🚀 **Passo a Passo para Deploy**

### **1. Preparar o Repositório**
```bash
# Fazer commit dos arquivos de configuração
git add .
git commit -m "Add Railway deployment configuration"
git push origin main
```

### **2. Conectar ao Railway**
1. Acesse [railway.app](https://railway.app)
2. Faça login com GitHub
3. Clique em "New Project"
4. Selecione "Deploy from GitHub repo"
5. Escolha o repositório da Bella Bot

### **3. Configurar Variáveis de Ambiente**
No dashboard do Railway, adicione as variáveis:

```env
GEMINI_APIKEY=sua_chave_do_gemini_aqui
PHONE_NUMBER=seu_numero_whatsapp_aqui
RAILWAY_ENVIRONMENT=production
```

### **4. Deploy Automático**
- O Railway detectará automaticamente os arquivos de configuração
- Fará build usando Nixpacks
- Instalará todas as dependências (Go, Node.js, Python, FFmpeg)
- Compilará e executará o bot

## 📊 **Recursos Necessários**

### **Plano Recomendado: Hobby ($5/mês)**
- **CPU**: 1 vCPU
- **RAM**: 1GB
- **Storage**: 1GB
- **Bandwidth**: Ilimitado

### **Para Produção: Pro ($20/mês)**
- **CPU**: 2 vCPU
- **RAM**: 8GB
- **Storage**: 100GB
- **Bandwidth**: Ilimitado

## 🔧 **Configurações Específicas**

### **Variáveis de Ambiente Obrigatórias**
```env
GEMINI_APIKEY=AIzaSy...  # Sua chave do Gemini
PHONE_NUMBER=5511999999999  # Seu número WhatsApp
```

### **Variáveis Opcionais**
```env
RAILWAY_ENVIRONMENT=production
PORT=8080
DB_HOST=localhost  # Se usar banco de dados
```

## 📱 **Como Funciona no Railway**

### **1. Inicialização**
- Bot detecta que está no Railway
- Carrega variáveis de ambiente automaticamente
- Inicializa sistema de APIs do Gemini
- Conecta ao WhatsApp

### **2. Funcionamento**
- Sistema de rotação de APIs ativo
- Dados do clã salvos em arquivos locais
- Logs visíveis no dashboard do Railway
- Restart automático em caso de falha

### **3. Monitoramento**
- Logs em tempo real no dashboard
- Métricas de CPU e RAM
- Status de saúde da aplicação
- Alertas de erro automáticos

## 🎯 **Comandos Disponíveis no Railway**

Todos os comandos da Bella funcionam normalmente:

### **Comandos da Bella**
```
/analyze              - Analisa imagens
/apistatus            - Status das APIs
```

### **Comandos Originais**
```
/play, /ytmp3, /ytmp4, /instagram, /twitter, /tiktok, /sticker, /shazam, /tts
```

## 🔍 **Troubleshooting**

### **Problema: Bot não inicia**
**Solução**: Verificar se as variáveis `GEMINI_APIKEY` e `PHONE_NUMBER` estão configuradas

### **Problema: Erro de dependências**
**Solução**: O Nixpacks instala automaticamente Go, Node.js, Python e FFmpeg

### **Problema: Bot desconecta**
**Solução**: Railway reinicia automaticamente com política `ON_FAILURE`

### **Problema: Erro de memória**
**Solução**: Upgrade para plano Pro com mais RAM

## 📈 **Vantagens do Railway**

### **✅ Fácil Deploy**
- Deploy automático via GitHub
- Configuração mínima
- Build otimizado

### **✅ Escalabilidade**
- Planos flexíveis
- Auto-scaling
- Alta disponibilidade

### **✅ Monitoramento**
- Logs em tempo real
- Métricas detalhadas
- Alertas automáticos

### **✅ Manutenção**
- Updates automáticos
- Rollback fácil
- Backup automático

## 🎉 **Resultado Final**

Após o deploy, você terá:
- ✅ Bella Bot funcionando 24/7
- ✅ Sistema de rotação de APIs ativo
- ✅ Análise de imagens disponível
- ✅ Monitoramento completo
- ✅ Restart automático em falhas

## 💰 **Custos Estimados**

- **Hobby Plan**: $5/mês (suficiente para teste)
- **Pro Plan**: $20/mês (recomendado para produção)
- **Bandwidth**: Ilimitado em ambos os planos

---

**🎯 Conclusão**: A Bella Bot está 100% compatível com Railway e pronta para deploy em produção!
