package middleware

import (
	"html"
	"regexp"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func SecurityHeaders() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("X-XSS-Protection", "1; mode=block")
		c.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Set("Referrer-Policy", "no-referrer")
		c.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")

		return c.Next()
	}
}

func SanitizeInput() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if c.Method() == "POST" || c.Method() == "PUT" || c.Method() == "PATCH" {
			contentType := c.Get("Content-Type")
			if strings.Contains(contentType, "application/json") {
				body := c.Body()
				sanitized := sanitizeString(string(body))

				if containsMaliciousPatterns(sanitized) {
					return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
						"error": "Invalid input detected",
						"code":  400,
					})
				}
			}
		}

		return c.Next()
	}
}

func sanitizeString(input string) string {
	input = html.EscapeString(input)
	input = strings.ReplaceAll(input, "\x00", "")
	return input
}

func containsMaliciousPatterns(input string) bool {
	xssPatterns := []string{
		`<script[^>]*>.*?</script>`,
		`javascript:`,
		`onerror\s*=`,
		`onload\s*=`,
		`onclick\s*=`,
		`<iframe`,
		`eval\(`,
		`expression\(`,
	}

	sqlPatterns := []string{
		`(\bOR\b|\bAND\b).*=.*`,
		`UNION.*SELECT`,
		`DROP\s+TABLE`,
		`INSERT\s+INTO`,
		`DELETE\s+FROM`,
		`--\s*$`,
		`;.*--`,
	}

	allPatterns := append(xssPatterns, sqlPatterns...)

	for _, pattern := range allPatterns {
		matched, _ := regexp.MatchString(`(?i)`+pattern, input)
		if matched {
			return true
		}
	}

	return false
}

func ValidateContentType(allowedTypes ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		contentType := c.Get("Content-Type")

		for _, allowed := range allowedTypes {
			if strings.Contains(contentType, allowed) {
				return c.Next()
			}
		}

		return c.Status(fiber.StatusUnsupportedMediaType).JSON(fiber.Map{
			"error": "Unsupported content type",
			"code":  415,
		})
	}
}
