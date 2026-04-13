package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/url"
	"strings"
	"time"
	"user_management_api/internal/utils"
	"user_management_api/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

type CustomeResponseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *CustomeResponseWriter) Write(data []byte) (n int, err error) {
	w.body.Write(data)
	return w.ResponseWriter.Write(data)
}

func LoggerMiddleware(httpLogger *zerolog.Logger) gin.HandlerFunc {

	return func(c *gin.Context) {
		start := time.Now()

		contentType := c.GetHeader("Content-Type")
		requestBody := make(map[string]any)
		var formFiles []map[string]any
		var sensitiveFiels = []string{
			"password",
		}

		if strings.HasPrefix(contentType, "multipart/form-data") {
			if err := c.Request.ParseMultipartForm(32 << 20); err == nil && c.Request.MultipartForm != nil {
				// For value
				for key, value := range c.Request.MultipartForm.Value {
					if len(value) == 1 {
						requestBody[key] = value[0]
					} else {
						requestBody[key] = value
					}
				}
				// for file
				for field, files := range c.Request.MultipartForm.File {
					for _, file := range files {
						formFiles = append(formFiles, map[string]any{
							"field":       field,
							"fileName":    file.Filename,
							"size":        utils.FormatFileSize(file.Size),
							"contentType": file.Header.Get("Content-Type"),
						})
					}
				}

				if len(formFiles) > 0 {
					requestBody["form_file"] = formFiles
				}
			}
		} else {
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err != nil {
				httpLogger.Error().Err(err).Msg("Error reading body")
			}

			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

			if strings.Contains(contentType, "application/json") {
				_ = json.Unmarshal(bodyBytes, &requestBody)

			} else {
				values, _ := url.ParseQuery(string(bodyBytes))
				for key, value := range values {
					if len(value) == 1 {
						requestBody[key] = value[0]
					} else {
						requestBody[key] = value
					}
				}
			}
		}

		customWriter := &CustomeResponseWriter{
			body:           bytes.NewBufferString(""),
			ResponseWriter: c.Writer}
		c.Writer = customWriter

		c.Next()
		duration := time.Since(start)

		statusCode := c.Writer.Status()
		responseContentType := c.Writer.Header().Get("Content-Type")
		responseBodyRaw := customWriter.body.String()
		var responseBodyParse interface{}
		if strings.HasPrefix(responseContentType, "image/") {
			responseBodyParse = "[BINARY DATA]"

		} else if strings.HasPrefix(responseContentType, "application/json") ||
			strings.HasPrefix(strings.TrimSpace(responseBodyRaw), "{") ||
			strings.HasPrefix(strings.TrimSpace(responseBodyRaw), "[") {
			if err := json.Unmarshal([]byte(responseBodyRaw), &responseBodyParse); err != nil {
				responseBodyParse = responseBodyRaw
			}
		} else {
			responseBodyParse = responseBodyRaw
		}

		logEvent := httpLogger.Info()
		if statusCode >= 500 {
			logEvent = httpLogger.Error()
		} else if statusCode >= 400 {
			logEvent = httpLogger.Warn()
		}

		logEvent.
			Str("trace_id", logger.GetTraceId(c.Request.Context())).
			Str("method", c.Request.Method).
			Str("path", c.Request.URL.Path).
			Str("query", c.Request.URL.RawQuery).
			Str("client_ip", c.ClientIP()).
			Str("user_agent", c.Request.UserAgent()).
			Str("referer", c.Request.Referer()).
			Str("protocol", c.Request.Proto).
			Str("host", c.Request.Host).
			Str("remote_addr", c.Request.RemoteAddr).
			Str("request_uri", c.Request.RequestURI).
			Interface("Headers", c.Request.Header).
			Int("status", statusCode).
			Int64("duration", duration.Milliseconds()).
			Interface("body", utils.SentizeRequestBody(requestBody, sensitiveFiels)).
			Interface("response_raw_body", responseBodyParse).
			Msg("HTTP Request")
	}
}
