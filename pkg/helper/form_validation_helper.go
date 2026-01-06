package helper

import (
    "errors"
    "github.com/go-playground/validator/v10"
)

// Struct untuk format error cantik
type FieldError struct {
    Field   string `json:"field"`
    Message string `json:"message"`
}

// Fungsi Helper untuk membedah error validator
func FormatValidationError(err error) []FieldError {
    var ve validator.ValidationErrors
    if errors.As(err, &ve) {
        out := make([]FieldError, len(ve))
        for i, fe := range ve {
            out[i] = FieldError{
                Field:   fe.Field(), // Nama field struct (Case Sensitive)
                Message: msgForTag(fe), // Custom message logic
            }
        }
        return out
    }
    // Jika error bukan dari validator (misal JSON syntax error)
    return []FieldError{{Field: "global", Message: err.Error()}}
}

// Mapping pesan error sederhana (bisa dikembangkan jadi multi-language)
func msgForTag(fe validator.FieldError) string {
    switch fe.Tag() {
    case "required":
        return "This field is required"
    case "email":
        return "Invalid email format"
    case "min":
        return "Value is too short"
    case "numeric":
        return "Value must be numeric"
    }
    return fe.Error() // Default message
}