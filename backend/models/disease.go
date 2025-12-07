package models

// Severity represents the severity level of a plant disease
type Severity string

const (
	SeverityHealthy  Severity = "Healthy"
	SeverityMild     Severity = "Mild"
	SeverityModerate Severity = "Moderate"
	SeveritySevere   Severity = "Severe"
)

// PlantType represents the type of plant
type PlantType string

const (
	PlantTypeApple   PlantType = "Apple"
	PlantTypeTomato  PlantType = "Tomato"
	PlantTypePotato  PlantType = "Potato"
	PlantTypeCorn    PlantType = "Corn"
	PlantTypeGrape   PlantType = "Grape"
	PlantTypeUnknown PlantType = "Unknown"
)

// DiseaseResult represents the result of disease detection analysis
type DiseaseResult struct {
	ID          string    `json:"id"`
	ImageURI    string    `json:"imageUri"`
	PlantType   PlantType `json:"plantType"`
	DiseaseName string    `json:"diseaseName"`
	Confidence  float64   `json:"confidence"` // 0-100
	Severity    Severity  `json:"severity"`
	Description string    `json:"description"`
	Treatments  []string  `json:"treatments"`
	Timestamp   int64     `json:"timestamp"`
}

// AnalysisResponse represents the API response for image analysis
type AnalysisResponse struct {
	Success bool           `json:"success"`
	Data    *DiseaseResult `json:"data,omitempty"`
	Error   string         `json:"error,omitempty"`
}
