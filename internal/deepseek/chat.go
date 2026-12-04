package deepseek

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const DefaultModel = "deepseek-flash"
const endpoint = "https://api.deepseek.com/chat/completions"
const (
	Chat      = "chat"
	Translate = "translate"
	Proofread = "proofread"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

var client = &http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func Stream(ctx context.Context, key, model, task, language, input string, history []Message, update func(string)) (string, error) {
	return stream(ctx, client, endpoint, key, model, task, language, input, history, update)
}

func stream(ctx context.Context, httpClient *http.Client, address, key, model, task, language, input string, history []Message, update func(string)) (string, error) {
	if strings.TrimSpace(key) == "" {
		return "", errors.New("Hãy lưu khóa API trong Cấu hình DeepSeek.")
	}
	if strings.TrimSpace(model) == "" || strings.TrimSpace(input) == "" {
		return "", errors.New("Cần tên mô hình và nội dung.")
	}
	if utf8.RuneCountInString(input) > 16000 {
		return "", errors.New("Mỗi lượt gửi tối đa 16.000 ký tự.")
	}
	prompt := "Trả lời hữu ích bằng ngôn ngữ của người dùng."
	switch task {
	case Translate:
		if strings.TrimSpace(language) == "" {
			return "", errors.New("Hãy chọn ngôn ngữ đích.")
		}
		prompt = "Dịch văn bản sang " + language + ". Giữ định dạng, số và tên riêng. Chỉ trả bản dịch."
	case Proofread:
		prompt = "Soát chính tả tiếng Việt. Liệt kê chỗ nghi sai, giải thích ngắn và cung cấp bản đề xuất; giữ nguyên tên riêng nếu chưa chắc."
	case Chat:
	default:
		return "", errors.New("Tác vụ DeepSeek không hợp lệ.")
	}
	messages := []Message{{"system", prompt}}
	if task == Chat {
		// Retain complete turns, in order. The on-screen transcript is separate.
		start := max(0, len(history)-20)
		for start < len(history) && history[start].Role != "user" {
			start++
		}
		messages = append(messages, history[start:]...)
	}
	messages = append(messages, Message{"user", input})
	payload, err := json.Marshal(struct {
		Model    string    `json:"model"`
		Messages []Message `json:"messages"`
		Stream   bool      `json:"stream"`
	}{model, messages, true})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	resp, err := httpClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", errors.New("Kết nối DeepSeek thất bại hoặc hết thời gian chờ.")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		hints := map[int]string{401: "Kiểm tra khóa API.", 402: "Kiểm tra số dư tài khoản.", 429: "Đã chạm giới hạn yêu cầu. Hãy thử lại sau.", 400: "Kiểm tra mô hình hoặc độ dài hội thoại."}
		return "", fmt.Errorf("DeepSeek HTTP %d. %s", resp.StatusCode, hints[resp.StatusCode])
	}
	scanner := bufio.NewScanner(io.LimitReader(resp.Body, 8<<20))
	scanner.Buffer(make([]byte, 4096), 1<<20)
	var answer strings.Builder
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			if answer.Len() == 0 {
				return "", errors.New("DeepSeek đã kết thúc mà chưa trả nội dung.")
			}
			return norm.NFC.String(answer.String()), nil
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
			Error json.RawMessage `json:"error"`
		}
		if err = json.Unmarshal([]byte(data), &chunk); err != nil || (len(chunk.Error) > 0 && string(chunk.Error) != "null") {
			return "", errors.New("DeepSeek trả luồng dữ liệu không hợp lệ.")
		}
		if len(chunk.Choices) > 0 && chunk.Choices[0].Delta.Content != "" {
			answer.WriteString(chunk.Choices[0].Delta.Content)
			if answer.Len() > 256<<10 {
				return "", errors.New("Câu trả lời vượt giới hạn bộ nhớ.")
			}
			if update != nil {
				update(answer.String())
			}
		}
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	return "", errors.New("Luồng DeepSeek bị ngắt. Có thể gửi lại lượt này.")
}
