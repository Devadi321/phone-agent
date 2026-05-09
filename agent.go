package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func runAgent(model string) {
	fmt.Println("🤖 Phone Agent ready. Type 'voice' for voice mode, or ask anything.")
	fmt.Println("Commands: /help, /voice, /files, /sms, /camera, /quit")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		switch {
		case input == "/quit" || input == "/q":
			fmt.Println("👋 Bye.")
			return
		case input == "/help":
			printHelp()
		case input == "/voice":
			handleVoiceMode(model)
		case input == "/files":
			fmt.Print("Path [/sdcard]: ")
			if scanner.Scan() {
				path := strings.TrimSpace(scanner.Text())
				if path == "" {
					path = "/sdcard"
				}
				out, err := listDir(path)
				if err != nil {
					fmt.Printf("Error: %v\n", err)
				} else {
					fmt.Println(out)
				}
			}
		case input == "/sms":
			sms, err := listSMS(10)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println(sms)
			}
		case input == "/camera":
			path, err := takePhoto()
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("📸 Photo saved: %s\n", path)
			}
		default:
			response, err := askLLM(SYSTEM_PROMPT, input, model)
			if err != nil {
				fmt.Printf("LLM error: %v\n", err)
				continue
			}
			processResponse(response)
		}
	}
}

func handleVoiceMode(model string) {
	fmt.Print("⏱️  Recording time in seconds [5]: ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	durStr := strings.TrimSpace(scanner.Text())
	secs := 5
	if durStr != "" {
		if n, err := strconv.Atoi(durStr); err == nil && n > 0 {
			secs = n
		}
	}

	fmt.Printf("🎤 Recording for %d seconds...\n", secs)
	path := fmt.Sprintf("/data/data/com.termux/files/home/tmp_voice_%d.aac", secs)
	cmdOutput, err := recordAudioRaw(path, secs)
	if err != nil {
		fmt.Printf("Recording failed: %v\n", err)
		return
	}
	_ = cmdOutput
	defer os.Remove(path)

	fmt.Println("📝 Transcribing...")
	text, err := transcribeWithWhisper(path)
	if err != nil {
		fmt.Printf("Transcription failed: %v\n", err)
		fmt.Println("Falling back to whisper.cpp...")
		text, err = transcribeWhisperCPP(path)
		if err != nil {
			fmt.Printf("All transcription failed: %v\n", err)
			return
		}
	}

	fmt.Printf("You said: %s\n", text)
	response, err := askLLM(SYSTEM_PROMPT, text, model)
	if err != nil {
		fmt.Printf("LLM error: %v\n", err)
		return
	}
	processResponse(response)
}

func recordAudioRaw(path string, secs int) (string, error) {
	cmd := fmt.Sprintf("termux-microphone-record -f %s -l %d -e aac 2>&1", path, secs)
	out, err := shell(cmd)
	return out, err
}

func transcribeWhisperCPP(audioPath string) (string, error) {
	out, err := shell(fmt.Sprintf(
		"whisper %s --model tiny --output_format txt --output_dir /data/data/com.termux/files/home/tmp 2>&1",
		audioPath))
	if err != nil {
		return "", fmt.Errorf("%s: %w", out, err)
	}
	txtPath := strings.TrimSuffix(audioPath, ".aac") + ".txt"
	data, err := os.ReadFile(txtPath)
	if err != nil {
		return "", err
	}
	os.Remove(txtPath)
	return strings.TrimSpace(string(data)), nil
}

func processResponse(response string) {
	response = strings.TrimSpace(response)

	if strings.HasPrefix(response, "TOOL:") {
		handleToolCall(response)
		return
	}

	if strings.HasPrefix(response, "ANSWER:") {
		response = strings.TrimPrefix(response, "ANSWER:")
		response = strings.TrimSpace(response)
	}

	fmt.Printf("🤖 %s\n", response)
	go speak(response)
}

func handleToolCall(response string) {
	re := regexp.MustCompile(`TOOL:\s*(\w+)\((.+)\)`)
	matches := re.FindStringSubmatch(response)
	if len(matches) < 3 {
		fmt.Printf("Unknown tool format: %s\n", response)
		return
	}

	toolName := matches[1]
	args := strings.Trim(matches[2], `"'`)
	fmt.Printf("🔧 Calling %s(%s)...\n", toolName, args)

	result := executeTool(toolName, args)
	fmt.Printf("Result: %s\n", result)
}

func executeTool(name, args string) string {
	switch name {
	case "speak":
		if err := speak(args); err != nil {
			return fmt.Sprintf("TTS error: %v", err)
		}
		return "Spoken."
	case "list_sms":
		limit := 10
		if n, err := strconv.Atoi(args); err == nil {
			limit = n
		}
		sms, err := listSMS(limit)
		if err != nil {
			return fmt.Sprintf("SMS error: %v", err)
		}
		return sms
	case "send_sms":
		parts := splitArgs(args)
		if len(parts) < 2 {
			return "Usage: send_sms(number, message)"
		}
		if err := sendSMS(parts[0], parts[1]); err != nil {
			return fmt.Sprintf("SMS send error: %v", err)
		}
		return "SMS sent."
	case "take_photo":
		path, err := takePhoto()
		if err != nil {
			return fmt.Sprintf("Camera error: %v", err)
		}
		return fmt.Sprintf("Photo saved: %s", path)
	case "get_clipboard":
		text, err := getClipboard()
		if err != nil {
			return fmt.Sprintf("Clipboard error: %v", err)
		}
		return text
	case "set_clipboard":
		if err := setClipboard(args); err != nil {
			return fmt.Sprintf("Clipboard error: %v", err)
		}
		return "Clipboard set."
	case "notify":
		parts := splitArgs(args)
		if len(parts) < 2 {
			return "Usage: notify(title, content)"
		}
		if err := notify(parts[0], parts[1]); err != nil {
			return fmt.Sprintf("Notify error: %v", err)
		}
		return "Notification sent."
	case "battery_status":
		status, err := batteryStatus()
		if err != nil {
			return fmt.Sprintf("Battery error: %v", err)
		}
		return status
	case "wifi_info":
		info, err := wifiInfo()
		if err != nil {
			return fmt.Sprintf("WiFi error: %v", err)
		}
		return info
	case "location":
		loc, err := getLocation()
		if err != nil {
			return fmt.Sprintf("Location error: %v", err)
		}
		return loc
	case "vibrate":
		ms := 500
		if n, err := strconv.Atoi(args); err == nil {
			ms = n
		}
		if err := vibrate(ms); err != nil {
			return fmt.Sprintf("Vibrate error: %v", err)
		}
		return "Vibrated."
	case "list_dir":
		path := args
		if path == "" {
			path = "/sdcard"
		}
		out, err := listDir(path)
		if err != nil {
			return fmt.Sprintf("List error: %v", err)
		}
		return out
	case "read_file":
		data, err := readFile(args)
		if err != nil {
			return fmt.Sprintf("Read error: %v", err)
		}
		if len(data) > 2000 {
			data = data[:2000] + "\n... (truncated)"
		}
		return data
	case "write_file":
		parts := splitArgs(args)
		if len(parts) < 2 {
			return "Usage: write_file(path, content)"
		}
		if err := writeFile(parts[0], parts[1]); err != nil {
			return fmt.Sprintf("Write error: %v", err)
		}
		return "File written."
	case "file_exists":
		if fileExists(args) {
			return "File exists."
		}
		return "File does not exist."
	case "set_volume":
		parts := splitArgs(args)
		if len(parts) < 2 {
			return "Usage: set_volume(stream, level)"
		}
		level, _ := strconv.Atoi(parts[1])
		if err := setVolume(parts[0], level); err != nil {
			return fmt.Sprintf("Volume error: %v", err)
		}
		return fmt.Sprintf("Volume %s set to %d.", parts[0], level)
	case "set_brightness":
		level, _ := strconv.Atoi(args)
		if err := setBrightness(level); err != nil {
			return fmt.Sprintf("Brightness error: %v", err)
		}
		return fmt.Sprintf("Brightness set to %d.", level)
	case "shell":
		out, err := shell(args)
		if err != nil {
			return fmt.Sprintf("Shell error: %v\n%s", err, out)
		}
		return out
	default:
		return fmt.Sprintf("Unknown tool: %s", name)
	}
}

func splitArgs(s string) []string {
	parts := strings.SplitN(s, ",", 2)
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
		parts[i] = strings.Trim(parts[i], `"'`)
	}
	return parts
}

func printHelp() {
	fmt.Println(`
📱 Phone Agent Commands:

/voice     — Record voice, transcribe, send to LLM
/files     — Browse files on the phone
/sms       — Read recent SMS messages
/camera    — Take a photo with the rear camera
/quit      — Exit

Natural language examples:
  "What's my battery at?"
  "Read my last 3 SMS messages"
  "Take a photo"
  "Create a note called todo.txt with my grocery list"
  "What files are in my Downloads folder?"
  "Set my volume to 50%"
  "Send an SMS to mom saying I'll be late"
  "Read me the contents of /sdcard/notes.txt"`)
}
