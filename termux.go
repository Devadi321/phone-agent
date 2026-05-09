package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
)

// ─────────────────────────── Voice ───────────────────────────

func recordAudio(durationSeconds int) ([]byte, error) {
	path := "/data/data/com.termux/files/home/tmp_agent_input.aac"
	cmd := exec.Command("termux-microphone-record",
		"-f", path,
		"-l", fmt.Sprintf("%d", durationSeconds),
		"-e", "aac",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("mic: %s: %w", string(out), err)
	}
	data, err := os.ReadFile(path)
	os.Remove(path)
	return data, err
}

func transcribeWithWhisper(audioPath string) (string, error) {
	cmd := exec.Command("whisper", audioPath,
		"--model", "tiny",
		"--output_format", "txt",
		"--output_dir", "/data/data/com.termux/files/home/tmp",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("whisper: %s: %w", string(out), err)
	}
	txtPath := strings.TrimSuffix(audioPath, ".aac") + ".txt"
	data, err := os.ReadFile(txtPath)
	if err != nil {
		return "", err
	}
	os.Remove(txtPath)
	return strings.TrimSpace(string(data)), nil
}

func speak(text string) error {
	text = strings.ReplaceAll(text, `"`, `\"`)
	return exec.Command("termux-tts-speak", text).Run()
}

// ─────────────────────────── SMS ───────────────────────────

func listSMS(limit int) (string, error) {
	out, err := exec.Command("termux-sms-list",
		"-l", fmt.Sprintf("%d", limit),
		"-t", "inbox").Output()
	if err != nil {
		return "", err
	}
	var msgs []struct {
		Number string `json:"number"`
		Body   string `json:"body"`
		Date   string `json:"received"`
	}
	if err := json.Unmarshal(out, &msgs); err != nil {
		return "", err
	}
	var lines []string
	for _, m := range msgs {
		lines = append(lines, fmt.Sprintf("From %s: %s", m.Number, m.Body))
	}
	return strings.Join(lines, "\n"), nil
}

func sendSMS(number, message string) error {
	return exec.Command("termux-sms-send",
		"-n", number, message).Run()
}

// ─────────────────────────── Camera ───────────────────────────

func takePhoto() (string, error) {
	path := "/sdcard/DCIM/agent_photo.jpg"
	if out, err := exec.Command("termux-camera-photo",
		"-c", "0", path).CombinedOutput(); err != nil {
		return "", fmt.Errorf("camera: %s: %w", string(out), err)
	}
	return path, nil
}

// ─────────────────────────── Clipboard ───────────────────────────

func getClipboard() (string, error) {
	out, err := exec.Command("termux-clipboard-get").Output()
	return strings.TrimSpace(string(out)), err
}

func setClipboard(text string) error {
	cmd := exec.Command("termux-clipboard-set", text)
	return cmd.Run()
}

// ─────────────────────────── Notifications ───────────────────────────

func notify(title, content string) error {
	return exec.Command("termux-notification",
		"--title", title,
		"--content", content,
		"--priority", "high",
	).Run()
}

// ─────────────────────────── Device Info ───────────────────────────

func batteryStatus() (string, error) {
	out, err := exec.Command("termux-battery-status").Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func wifiInfo() (string, error) {
	out, err := exec.Command("termux-wifi-connectioninfo").Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func getLocation() (string, error) {
	out, err := exec.Command("termux-location").Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func vibrate(ms int) error {
	return exec.Command("termux-vibrate",
		"-d", fmt.Sprintf("%d", ms)).Run()
}

// ─────────────────────────── Files ───────────────────────────

func listDir(path string) (string, error) {
	out, err := exec.Command("ls", "-la", path).Output()
	return string(out), err
}

func readFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func writeFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0644)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// ─────────────────────────── System ───────────────────────────

func setVolume(stream string, level int) error {
	return exec.Command("termux-volume", stream,
		fmt.Sprintf("%d", level)).Run()
}

func setBrightness(level int) error {
	return exec.Command("termux-brightness",
		fmt.Sprintf("%d", level)).Run()
}

func shell(command string) (string, error) {
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = "/data/data/com.termux/files/home"
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// ─────────────────────────── LLM ───────────────────────────

func askLLM(systemPrompt, userMessage, model string) (string, error) {
	apiKey := os.Getenv("LLM_API_KEY")
	if apiKey == "" {
		log.Fatal("Set LLM_API_KEY env var")
	}

	baseURL := os.Getenv("LLM_BASE_URL")
	if baseURL == "" {
		baseURL = "https://api.deepseek.com/v1/chat/completions"
	}
	if model == "" {
		model = os.Getenv("LLM_MODEL")
	}
	if model == "" {
		model = "deepseek-chat"
	}

	payload := map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userMessage},
		},
		"max_tokens": 1024,
	}

	body, _ := json.Marshal(payload)

	cmd := exec.Command("curl", "-s",
		baseURL,
		"-H", "Authorization: Bearer "+apiKey,
		"-H", "Content-Type: application/json",
		"-d", string(body))

	out, err := cmd.Output()
	if err != nil {
		return "", err
	}

	var resp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.Unmarshal(out, &resp); err != nil {
		return "", fmt.Errorf("parse error: %w (body: %s)", err, string(out))
	}
	if resp.Error != nil {
		return "", fmt.Errorf("API error: %s", resp.Error.Message)
	}
	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response from LLM")
	}
	return resp.Choices[0].Message.Content, nil
}
