package electrolyte

import (
    "errors"
    "testing"
    "github.com/wyw14/cry-155/internal/model"
)

func TestElectrolyteRetryIdentitySurvivesServiceBoundary(t *testing.T) { wrapped := RouteError(model.ErrTransientTemperature); if !errors.Is(wrapped, model.ErrTransientTemperature) { t.Fatalf("identity lost: %v", wrapped) } }
