package api

import (
	"github.com/wyw14/cry-155/internal/service"
	"net/http"
)

func ResultResponse(w http.ResponseWriter, engine *service.Engine) {
	writeJSON(w, map[string]any{"campaign": CampaignPayload(engine), "quality": engine.QualitySummary(), "harvest": engine.HarvestSummary()})
}
func StatusResponse(w http.ResponseWriter, engine *service.Engine) {
	writeJSON(w, map[string]any{"campaign": CampaignPayload(engine), "cells": CellPayload(engine.Cells())})
}
