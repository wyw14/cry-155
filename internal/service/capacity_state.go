package service

import (
	"github.com/wyw14/cry-155/internal/assay"
	"github.com/wyw14/cry-155/internal/campaign"
	"github.com/wyw14/cry-155/internal/cell"
	"github.com/wyw14/cry-155/internal/crane"
	"github.com/wyw14/cry-155/internal/electrolyte"
	"github.com/wyw14/cry-155/internal/harvest"
	"github.com/wyw14/cry-155/internal/journal"
	"github.com/wyw14/cry-155/internal/model"
	"github.com/wyw14/cry-155/internal/quality"
	"github.com/wyw14/cry-155/internal/rectifier"
	"github.com/wyw14/cry-155/internal/shortguard"
)

func (e *Engine) OperationalLedgers() map[string]map[string]int {
	result := map[string]map[string]int{}
	result["process_limits"] = model.NewProcessLimits(5).Operate("process")
	result["identity_index"] = model.NewIdentityIndex(5).Operate("identity")
	result["retention"] = journal.NewRetentionLedger(5).Operate("retention")
	result["checkpoints"] = journal.NewCheckpointBook(5).Operate("checkpoint")
	result["assay_report"] = assay.NewAssayReport(5).Operate("assay")
	result["quality_band"] = assay.NewQualityBand(5).Operate("band")
	result["cell_telemetry"] = cell.NewCellTelemetry(5).Operate("telemetry")
	result["epochs"] = cell.NewEpochBook(5).Operate("epoch")
	result["setpoints"] = rectifier.NewSetpointBook(5).Operate("setpoint")
	result["rectifier_calibration"] = rectifier.NewRectifierCalibration(5).Operate("calibration")
	result["campaign_audit"] = campaign.NewCampaignAudit(5).Operate("campaign")
	result["electrolyte_balance"] = electrolyte.NewBalanceBook(5).Operate("balance")
	result["headers"] = electrolyte.NewHeaderPolicy(5).Operate("header")
	result["quality_score"] = quality.NewQualityScore(5).Operate("score")
	result["diagnostics"] = quality.NewRuntimeDiagnostics(5).Operate("diagnostic")
	result["crane_schedule"] = crane.NewCraneSchedule(5).Operate("schedule")
	result["weight"] = harvest.NewWeightLedger(5).Operate("weight")
	result["commands"] = harvest.NewLaunchHistory(5).Operate("command")
	result["incidents"] = shortguard.NewIncidentHistory(5).Operate("incident")
	result["service_metrics"] = NewServiceMetrics(5).Operate("service")
	return result
}
