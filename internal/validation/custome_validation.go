package validation

import (
	"path/filepath"
	"regexp"
	"strings"
	"user_management_api/internal/utils"

	"github.com/go-playground/validator/v10"
)

func RegisterCustomValidator(v *validator.Validate) error {
	var blockedEmail = map[string]bool{
		"blacklist.com": true,
		"edu.vn":        true,
	}

	err := v.RegisterValidation("email_advanced", func(fl validator.FieldLevel) bool {
		email := fl.Field().String()
		parts := strings.Split(email, "@")
		if len(parts) != 2 {
			return false
		}
		domain := utils.NormalizeString(parts[1])
		return !blockedEmail[domain]
	})

	err = v.RegisterValidation("password_strong", func(fl validator.FieldLevel) bool {
		password := fl.Field().String()
		lower := regexp.MustCompile(`[a-z]`)
		upper := regexp.MustCompile(`[A-Z]`)
		digit := regexp.MustCompile(`[0-9]`)
		special := regexp.MustCompile(`[!@#$%^&*(),.?":{}|<>]`)

		if len(password) < 8 {
			return false
		}

		return lower.MatchString(password) &&
			upper.MatchString(password) &&
			digit.MatchString(password) &&
			special.MatchString(password)
	})

	var slugRegex = regexp.MustCompile(`^[a-z0-9]+(?:[-.][a-z0-9]+)*$`)
	err = v.RegisterValidation("slug", func(fl validator.FieldLevel) bool {
		return slugRegex.MatchString(fl.Field().String())
	})

	var searchRegex = regexp.MustCompile(`^[a-zA-Z0-9\s]+$`)
	err = v.RegisterValidation("search", func(fl validator.FieldLevel) bool {
		return searchRegex.MatchString(fl.Field().String())
	})

	err = v.RegisterValidation("file_extension", func(fl validator.FieldLevel) bool {
		fileName := fl.Field().String()
		allowStr := fl.Param()
		if allowStr == "" {
			return false
		}
		allowExt := strings.Fields(allowStr)
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(fileName)), ".")

		for _, allowed := range allowExt {
			if ext == strings.ToLower(allowed) {
				return true
			}
		}
		return false

	})
	if err != nil {
		return err
	}
	return nil
}
