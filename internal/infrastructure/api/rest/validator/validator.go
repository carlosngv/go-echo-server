package validator

// ? Here are custom validators for checking incoming HTTP requests for compliance with certain requirements.
import (
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

// ? Se usa un wrapper para usar un validator personalizado/externo
type wrapper struct {
	validator *validator.Validate
}

// ? echo.Validator solicitar definir una función Validate, para poder implementar su interfaz echo.Validator
func New() echo.Validator {
	return &wrapper{
		validator: validator.New(),
	}
}

func (w *wrapper) Validate(i interface{}) error {
	return w.validator.Struct(i)
}
