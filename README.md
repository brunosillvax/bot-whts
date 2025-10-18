# 🤖 Bot WhatsApp - Bruno Silva

[![Go Version](https://img.shields.io/badge/Go-1.22.3-blue.svg)](https://golang.org/)
[![WhatsApp](https://img.shields.io/badge/WhatsApp-Business-green.svg)](https://whatsapp.com/)
[![Gemini AI](https://img.shields.io/badge/Gemini-AI-orange.svg)](https://ai.google.dev/)
[![Square Cloud](https://img.shields.io/badge/Square%20Cloud-Deploy-purple.svg)](https://squarecloud.app/)

Bot inteligente para WhatsApp com personalidade única, sistema de rotação de APIs e funcionalidades avançadas.

## 🚀 **Características Principais**

### 🧠 **IA Avançada**
- **Personalidade Sarcástica**: Bot com personalidade única e divertida
- **Análise de Imagens**: Visão computacional com Gemini Vision
- **Sistema de Rotação**: 7+ APIs do Gemini com fallback automático
- **Rate Limiting**: Controle inteligente de requisições

### 📱 **Funcionalidades WhatsApp**
- **Chats Privados**: Respostas diretas e naturais
- **Grupos**: Ativação com "Bella," antes da mensagem
- **Stickers**: Criação automática de stickers
- **Mídia**: Download de vídeos e áudios

### 🎵 **Mídia e Entretenimento**
- **Música**: Download de MP3/MP4 do YouTube
- **Redes Sociais**: Instagram, Twitter, TikTok
- **Identificação**: Shazam para músicas
- **Texto para Voz**: TTS em português

## 🛠️ **Tecnologias**

- **Backend**: Go 1.22.3
- **WhatsApp**: Whatsmeow
- **IA**: Google Gemini (múltiplas APIs)
- **Frontend**: Node.js + Python
- **Deploy**: Square Cloud
- **Banco**: SQLite (local) / PostgreSQL (produção)

## ⚙️ **Instalação**

### **1. Clone o Repositório**
```bash
git clone https://github.com/brunosillvax/bot-whts.git
cd bot-whts
```

### **2. Configurar Variáveis**
```bash
cp env.example .env
```

Edite o arquivo `.env`:
```env
GEMINI_APIKEY=sua_chave_do_gemini
PHONE_NUMBER=5511999999999
```

### **3. Instalar Dependências**
```bash
# Go dependencies
go mod tidy

# Node.js dependencies
cd nodejs && npm install

# Python dependencies
cd ../python && pip install -r requirements.txt
```

### **4. Executar**
```bash
go run main.go
```

## 🚀 **Deploy no Square Cloud**

### **Configuração Automática**
O projeto já está configurado para deploy automático no Square Cloud:

**1. Conectar Repositório:**
- Acesse [squarecloud.app](https://squarecloud.app)
- Conecte o repositório GitHub
- Configure as variáveis de ambiente

**2. Variáveis Necessárias:**
```env
GEMINI_APIKEY=sua_chave_do_gemini
PHONE_NUMBER=5511999999999
PORT=8080
```

**3. Deploy:**
- Square Cloud detectará automaticamente os arquivos
- Build será executado sem erros
- Bot iniciará normalmente

## 🎮 **Comandos Disponíveis**

### **🤖 Comandos da IA**
```
/analyze              - Analisa imagens com IA
/apistatus            - Status das APIs do Gemini
```

### **🎵 Mídia e Entretenimento**
```
/play                 - Baixar músicas
/ytmp3               - YouTube para MP3
/ytmp4               - YouTube para MP4
/instagram           - Baixar do Instagram
/twitter             - Baixar do Twitter
/tiktok              - Baixar do TikTok
/shazam              - Identificar música
/tts                 - Texto para voz
```

### **🎨 Stickers e Mídia**
```
/sticker             - Criar sticker
/sticker2            - Sticker quadrado
```

## 🧠 **Personalidade da IA**

### **Características**
- **Sarcástica e Iônica**: Respostas divertidas e espirituosas
- **Especialista em Clash Royale**: Conhecimento sobre o jogo
- **Contextual**: Entende conversas e imagens
- **Multimodal**: Processa texto, imagens e áudio

### **Exemplos de Respostas**
```
Usuário: "oi bella"
Bella: "Oi, e daí? O que você quer agora?"

Usuário: "bella, baixa essa música"
Bella: "Qual música, burro? Manda o nome ou link aí."

Usuário: "bella, faz um sticker"
Bella: "Manda a imagem aí que eu faço o sticker pra você."
```

## 🔧 **Sistema de APIs**

### **Rotação Automática**
- **7+ APIs** do Gemini configuradas
- **Fallback automático** em caso de falha
- **Cooldown inteligente** para APIs com problema
- **Rate limiting** de 50 req/hora por API

### **Monitoramento**
- Status em tempo real das APIs
- Logs detalhados de uso
- Métricas de performance
- Alertas de falha

## 📊 **Arquitetura**

```
📦 Bot WhatsApp
├── 🧠 IA (Gemini)
│   ├── Sistema de Rotação
│   ├── Análise de Imagens
│   └── Personalidade
├── 📱 WhatsApp (Whatsmeow)
│   ├── Conexão
│   ├── Mensagens
│   └── Mídia
├── 🎵 Processamento
│   ├── Node.js (YouTube, etc)
│   ├── Python (IA, etc)
│   └── FFmpeg (Áudio/Video)
└── ☁️ Deploy (Square Cloud)
    ├── Build Automático
    ├── Restart Automático
    └── Monitoramento
```

## 🔒 **Segurança**

- **Variáveis de Ambiente**: Chaves sensíveis protegidas
- **Rate Limiting**: Prevenção de spam
- **Validação**: Input sanitization
- **Logs Seguros**: Sem exposição de dados sensíveis

## 📈 **Performance**

- **Build Otimizado**: `-ldflags="-s -w"`
- **Memória**: 1024MB (Square Cloud)
- **Concorrência**: Goroutines para performance
- **Cache**: Sistema inteligente de cache

## 🤝 **Contribuição**

1. Fork o projeto
2. Crie uma branch (`git checkout -b feature/nova-funcionalidade`)
3. Commit suas mudanças (`git commit -am 'Adiciona nova funcionalidade'`)
4. Push para a branch (`git push origin feature/nova-funcionalidade`)
5. Abra um Pull Request

## 📄 **Licença**

Este projeto está sob a licença MIT. Veja o arquivo [LICENSE](LICENSE) para mais detalhes.

## 👨‍💻 **Autor**

**Bruno Silva**
- GitHub: [@brunosillvax](https://github.com/brunosillvax)
- Repositório: [bot-whts](https://github.com/brunosillvax/bot-whts)

## 🆘 **Suporte**

Se encontrar algum problema:

1. Verifique os [Issues](https://github.com/brunosillvax/bot-whts/issues)
2. Abra um novo issue com detalhes
3. Verifique os logs do Square Cloud
4. Confirme as variáveis de ambiente

## 🎯 **Roadmap**

- [ ] Interface web para configuração
- [ ] Mais personalidades de IA
- [ ] Integração com mais redes sociais
- [ ] Sistema de plugins
- [ ] Dashboard de monitoramento

---

**🚀 Bot WhatsApp - Bruno Silva | Desenvolvido com ❤️**