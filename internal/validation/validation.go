package validation

import (
	"fmt"
	"strings"
	"user_management_api/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func InitValidator() error {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {

		return fmt.Errorf("failed to get validator engine")
	}
	err := RegisterCustomValidator(v)
	if err != nil {
		return err
	}
	return nil
}
func HandleValidationError(err error) gin.H {
	if validationError, ok := err.(validator.ValidationErrors); ok {
		errors := make(map[string]string)
		for _, e := range validationError {
			root := strings.Split(e.Namespace(), ".")[0]
			rawPath := strings.TrimPrefix(e.Namespace(), root+".")
			parts := strings.Split(rawPath, ".")
			for i, part := range parts {
				if strings.Contains(part, "[") {
					idx := strings.Index(part, "[")
					base := utils.CamelToSnakeCase(part[:idx])
					index := part[idx:]
					parts[i] = base + index
				} else {
					parts[i] = utils.CamelToSnakeCase(part)
				}
			}

			fieldPath := strings.Join(parts, ".")
			switch e.Tag() {
			case "gt":
				errors[fieldPath] = fmt.Sprintf("%s  must be greater than %s ", fieldPath, e.Param())
			case "lt":
				errors[fieldPath] = fmt.Sprintf("%s  must be lower than %s ", fieldPath, e.Param())
			case "slug":
				errors[fieldPath] = fieldPath + " chỉ được chứa slug " + e.Param()
			case "search":
				errors[fieldPath] = fieldPath + " chỉ được chứa ky tu " + e.Param()
			case "password_strong":
				errors[fieldPath] = fieldPath + " phai co it nhat 8 ky tu bao gom (chu thuong, so, chu hoa, ky tự đặc biệt)"
			case "email_advanced":
				errors[fieldPath] = fmt.Sprintf("%s nam trong danh bi cam", fieldPath)
			case "file_extension":
				allowedValues := strings.Join(strings.Split(e.Param(), " "), ",")
				errors[fieldPath] = fmt.Sprintf("%s chi cho phep extension la %s", fieldPath, allowedValues)
			case "oneof":
				errors[fieldPath] = fmt.Sprintf("%s chi cho phep %s ", fieldPath, e.Param())
			case "required":
				errors[fieldPath] = fieldPath + " khong dc rong " + e.Param()
			}
		}
		return gin.H{"error": errors}
	}
	return gin.H{
		"error":  "Yeu cau không hop le",
		"detail": err.Error()}
}
