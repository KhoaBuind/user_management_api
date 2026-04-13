package middleware

import (
	"bytes"
	"fmt"
	"net/http"
	"regexp"
	"runtime/debug"
	"strings"
	"user_management_api/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

func RecoveryMiddleware(recoveryLogger *zerolog.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				stack := debug.Stack()
				stack_at := ExtractFirstAppStackLine(stack)
				recoveryLogger.Error().
					Str("path", ctx.Request.URL.Path).
					Str("method", ctx.Request.Method).
					Str("client", ctx.ClientIP()).
					Str("request_id", ctx.GetHeader("X-Request-Id")).
					Str("panic", fmt.Sprintf("%v", err)).
					Str("stack_at", stack_at).
					Str("stack", string(stack)).Msg("Panic occurred")
				ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"code":    utils.ErrCodeInternal,
					"message": "Please try again later",
				})
			}
		}()
		ctx.Next()
	}
}

var stackLineReg = regexp.MustCompile(`(.+\.go:\d+)`)

func ExtractFirstAppStackLine(stack []byte) string {
	lines := bytes.Split(stack, []byte("\n"))
	for _, line := range lines {
		if bytes.Contains(line, []byte(".go")) &&
			!bytes.Contains(line, []byte("\n")) &&
			!bytes.Contains(line, []byte("/runtime/")) &&
			!bytes.Contains(line, []byte("/debug/")) &&
			!bytes.Contains(line, []byte("/recovery.go")) {
			cleanLine := strings.TrimSpace(string(line))
			match := stackLineReg.FindStringSubmatch(cleanLine)
			if len(match) > 1 {
				return match[1]
			}
		}
	}
	return ""
}
