package handlers

import (
	"context"
	"fmt"
	"gemini-api-backend/config"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type GeminiHandler struct {
	config *config.Config
}

type GenerateRequest struct {
	Prompt      string  `json:"prompt"`
	Model       string  `json:"model,omitempty"`
	MaxTokens   int     `json:"max_tokens,omitempty"`
	Temperature float32 `json:"temperature,omitempty"`
	TopP        float32 `json:"top_p,omitempty"`
	TopK        int32   `json:"top_k,omitempty"`
}

type ChatRequest struct {
	Messages    []Message `json:"messages"`
	Model       string    `json:"model,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float32   `json:"temperature,omitempty"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type GenerateResponse struct {
	Text      string    `json:"text"`
	Model     string    `json:"model"`
	Timestamp time.Time `json:"timestamp"`
}

func NewGeminiHandler(cfg *config.Config) *GeminiHandler {
	return &GeminiHandler{
		config: cfg,
	}
}

func (h *GeminiHandler) GenerateContent(c *fiber.Ctx) error {
	var req GenerateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
			"code":  400,
		})
	}

	if req.Prompt == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Prompt is required",
			"code":  400,
		})
	}

	if len(req.Prompt) > 10000 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Prompt exceeds maximum length of 10000 characters",
			"code":  400,
		})
	}

	req.Prompt = sanitizePrompt(req.Prompt)

	if req.Model == "" {
		req.Model = "gemini-2.5-flash"
	}

	if !isValidModel(req.Model) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid model name",
			"code":  400,
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := genai.NewClient(ctx, option.WithAPIKey(h.config.GeminiAPIKey))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to initialize Gemini client",
			"code":  500,
		})
	}
	defer client.Close()

	model := client.GenerativeModel(req.Model)

	if req.Temperature > 0 {
		model.Temperature = &req.Temperature
	}
	if req.TopP > 0 {
		model.TopP = &req.TopP
	}
	if req.TopK > 0 {
		model.TopK = &req.TopK
	}
	if req.MaxTokens > 0 {
		maxTokens := int32(req.MaxTokens)
		model.MaxOutputTokens = &maxTokens
	}

	model.SafetySettings = []*genai.SafetySetting{
		{
			Category:  genai.HarmCategoryHarassment,
			Threshold: genai.HarmBlockMediumAndAbove,
		},
		{
			Category:  genai.HarmCategoryHateSpeech,
			Threshold: genai.HarmBlockMediumAndAbove,
		},
		{
			Category:  genai.HarmCategorySexuallyExplicit,
			Threshold: genai.HarmBlockMediumAndAbove,
		},
		{
			Category:  genai.HarmCategoryDangerousContent,
			Threshold: genai.HarmBlockMediumAndAbove,
		},
	}

	resp, err := model.GenerateContent(ctx, genai.Text(req.Prompt))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Gemini API error: %v", err),
			"code":  500,
		})
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "No response generated",
			"code":  500,
		})
	}

	text := fmt.Sprintf("%v", resp.Candidates[0].Content.Parts[0])

	return c.JSON(GenerateResponse{
		Text:      text,
		Model:     req.Model,
		Timestamp: time.Now(),
	})
}

func (h *GeminiHandler) Chat(c *fiber.Ctx) error {
	var req ChatRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
			"code":  400,
		})
	}

	if len(req.Messages) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Messages array is required",
			"code":  400,
		})
	}

	if req.Model == "" {
		req.Model = "gemini-2.5-flash"
	}

	if !isValidModel(req.Model) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid model name",
			"code":  400,
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := genai.NewClient(ctx, option.WithAPIKey(h.config.GeminiAPIKey))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to initialize Gemini client",
			"code":  500,
		})
	}
	defer client.Close()

	model := client.GenerativeModel(req.Model)

	if req.Temperature > 0 {
		model.Temperature = &req.Temperature
	}

	cs := model.StartChat()
	cs.History = make([]*genai.Content, 0)

	for i, msg := range req.Messages {
		sanitizedContent := sanitizePrompt(msg.Content)

		if i < len(req.Messages)-1 {
			role := "user"
			if msg.Role == "assistant" || msg.Role == "model" {
				role = "model"
			}

			cs.History = append(cs.History, &genai.Content{
				Parts: []genai.Part{genai.Text(sanitizedContent)},
				Role:  role,
			})
		}
	}

	lastMessage := req.Messages[len(req.Messages)-1]
	resp, err := cs.SendMessage(ctx, genai.Text(sanitizePrompt(lastMessage.Content)))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Gemini API error: %v", err),
			"code":  500,
		})
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "No response generated",
			"code":  500,
		})
	}

	text := fmt.Sprintf("%v", resp.Candidates[0].Content.Parts[0])

	return c.JSON(GenerateResponse{
		Text:      text,
		Model:     req.Model,
		Timestamp: time.Now(),
	})
}

func sanitizePrompt(prompt string) string {
	prompt = strings.ReplaceAll(prompt, "\x00", "")
	prompt = strings.TrimSpace(prompt)
	return prompt
}

func isValidModel(model string) bool {
	validModels := []string{
		"gemini-2.5-flash",
		"gemini-2.5-pro",
		"gemini-1.0-pro",
		"gemini-pro",
		"gemini-pro-vision",
	}

	for _, valid := range validModels {
		if model == valid {
			return true
		}
	}
	return false
}
