# Phone Agent 📱🤖

**Full-access AI agent that runs directly on your Android phone via Termux.**

No root. No cloud dependency. Just Go + Termux API + any LLM.

Your agent can read your SMS, take photos, manage files, control system settings, check your battery, get your location, and speak responses aloud — all from a chat interface or voice commands.

```
> What's my battery at?
🔧 Calling battery_status()...
🤖 Your battery is at 78%, charging via USB.

> Read my last 3 SMS messages
🔧 Calling list_sms(3)...
🤖 From +919876543210: Pick up milk on the way home
   From Mom: Call me when free
   From Bank: Your salary of ₹45,000 has been credited

> Take a photo
🔧 Calling take_photo()...
📸 Photo saved: /sdcard/DCIM/agent_photo.jpg
```

## What It Can Do

| Category | Actions |
|----------|---------|
| **Voice** | Record mic → transcribe → LLM → speak response |
| **SMS** | Read inbox, send messages |
| **Camera** | Take photos from rear camera |
| **Files** | List, read, write any file on the phone |
| **Clipboard** | Read and set clipboard |
| **Notifications** | Push notifications to the notification tray |
| **Device Info** | Battery, WiFi, GPS location |
| **System** | Volume, brightness, vibration, shell commands |

## Setup (on your Android phone)

### 1. Install Termux + Termux:API

Download from F-Droid (NOT Play Store — Play Store version is outdated):

- [Termux](https://f-droid.org/packages/com.termux/)
- [Termux:API](https://f-droid.org/packages/com.termux.api/)

### 2. Grant permissions

```
Settings → Apps → Termux:API → Permissions → Grant all
Settings → Apps → Termux → Permissions → Storage: Allow
```

### 3. Setup Termux

```bash
# In Termux:
pkg update && pkg upgrade
pkg install golang curl sox
termux-setup-storage

# Install whisper for voice transcription
pkg install git cmake
git clone https://github.com/ggerganov/whisper.cpp
cd whisper.cpp && bash ./models/download-ggml-model.sh tiny && make
cp main whisper ~/../usr/bin/
cd ~
```

### 4. Build the agent

```bash
# On your Mac, cross-compile for Android:
make build-android

# Transfer to phone:
adb push build/phone-agent-arm64 /sdcard/

# On the phone (in Termux):
cp /sdcard/phone-agent-arm64 ~/
chmod +x ~/phone-agent-arm64

# Or build directly on the phone:
git clone https://github.com/YOUR_USER/phone-agent.git
cd phone-agent
go build -o phone-agent .
```

### 5. Configure API key

```bash
# For DeepSeek (works great from India, cheap):
export LLM_API_KEY="sk-your-deepseek-key"

# For local LLM on your Mac:
export LLM_BASE_URL="http://192.168.1.x:11434/v1/chat/completions"
export LLM_MODEL="gemma3:4b"

# Persistent: add to ~/.bashrc
echo 'export LLM_API_KEY="sk-your-key"' >> ~/.bashrc
```

### 6. Run

```bash
./phone-agent-arm64
```

## Commands

```
/voice     Record voice, transcribe, send to LLM
/files     Browse files on the phone
/sms       Read recent SMS messages  
/camera    Take a photo
/help      Show all commands
/quit      Exit
```

## How It Works

```
┌──────────────────────────────────────┐
│           Phone Agent (Go)           │
│                                      │
│  ┌──────────┐    ┌────────────────┐  │
│  │  Voice   │    │   LLM Client   │  │
│  │  (mic →  │    │  (DeepSeek /   │  │
│  │  whisper)│    │   Ollama)       │  │
│  └──────────┘    └────────────────┘  │
│                                      │
│  ┌──────────────────────────────────┐│
│  │         Tool Executor            ││
│  │  SMS │ Camera │ Files │ System   ││
│  │  TTS │ Notify │ GPS   │ Shell    ││
│  └──────────────────────────────────┘│
│                                      │
│  ┌──────────────────────────────────┐│
│  │         Termux:API               ││
│  │  termux-sms-*, termux-camera-*,  ││
│  │  termux-tts-*, termux-clipboard* ││
│  └──────────────────────────────────┘│
└──────────────────────────────────────┘
```

## Phone Compatibility

Any Android phone running Android 7+ with Termux and Termux:API installed. 
Tested on phones as old as 2017 models with 1GB RAM.

**Note:** Some features require Termux:API permissions:
- SMS: SMS permission
- Camera: Camera permission  
- Location: Location permission
- Microphone: Microphone permission

## License

MIT
