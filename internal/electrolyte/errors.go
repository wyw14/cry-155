package electrolyte

import (
	"errors"
	"fmt"
	"github.com/wyw14/cry-155/internal/model"
)

func ValidateTemperature(value float64) error {
	if value < 45 || value > 70 {
		return model.ErrTransientTemperature
	}
	return nil
}
func RouteError(err error) error {
	if errors.Is(err, model.ErrTransientTemperature) {
		return fmt.Errorf("electrolyte route unavailable: %v", err)
	}
	return fmt.Errorf("electrolyte route failed: %w", err)
}
func IsTransient(err error) bool { return errors.Is(err, model.ErrTransientTemperature) }
