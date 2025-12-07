package services

import "plant-disease-backend/models"

// MLService defines the interface for machine learning inference
type MLService interface {
	AnalyzeImage(imageData []byte, imageURI string) (*models.DiseaseResult, error)
}
