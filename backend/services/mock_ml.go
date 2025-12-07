package services

import (
	"fmt"
	"math/rand"
	"plant-disease-backend/models"
	"time"

	"github.com/google/uuid"
)

// MockMLService implements MLService with mock predictions
type MockMLService struct{}

// NewMockMLService creates a new mock ML service
func NewMockMLService() *MockMLService {
	return &MockMLService{}
}

// AnalyzeImage performs mock disease detection analysis
func (s *MockMLService) AnalyzeImage(imageData []byte, imageURI string) (*models.DiseaseResult, error) {
	// Simulate processing time
	time.Sleep(1500 * time.Millisecond)

	// Mock disease data
	mockDiseases := []struct {
		plantType   models.PlantType
		diseaseName string
		confidence  float64
		severity    models.Severity
		description string
		treatments  []string
	}{
		{
			plantType:   models.PlantTypeTomato,
			diseaseName: "Tomato Late Blight",
			confidence:  92.5,
			severity:    models.SeveritySevere,
			description: "Late blight is a serious disease caused by the fungus-like organism Phytophthora infestans. It can rapidly destroy tomato plants.",
			treatments: []string{
				"Remove and destroy infected plants immediately",
				"Apply copper-based fungicides",
				"Improve air circulation around plants",
				"Avoid overhead watering",
				"Use resistant varieties in future plantings",
			},
		},
		{
			plantType:   models.PlantTypeApple,
			diseaseName: "Apple Scab",
			confidence:  88.3,
			severity:    models.SeverityModerate,
			description: "Apple scab is a fungal disease that affects apple trees, causing dark, scabby lesions on leaves and fruit.",
			treatments: []string{
				"Apply fungicides during wet weather",
				"Rake and destroy fallen leaves",
				"Prune to improve air circulation",
				"Plant resistant varieties",
			},
		},
		{
			plantType:   models.PlantTypePotato,
			diseaseName: "Potato Early Blight",
			confidence:  85.7,
			severity:    models.SeverityMild,
			description: "Early blight is a common fungal disease affecting potato plants, characterized by dark spots with concentric rings.",
			treatments: []string{
				"Apply appropriate fungicides",
				"Practice crop rotation",
				"Remove infected plant debris",
				"Ensure proper spacing for air flow",
			},
		},
		{
			plantType:   models.PlantTypeCorn,
			diseaseName: "Healthy",
			confidence:  96.2,
			severity:    models.SeverityHealthy,
			description: "Your corn plant appears to be healthy with no signs of disease.",
			treatments: []string{
				"Continue regular watering schedule",
				"Maintain proper fertilization",
				"Monitor for any changes",
			},
		},
		{
			plantType:   models.PlantTypeGrape,
			diseaseName: "Grape Black Rot",
			confidence:  89.4,
			severity:    models.SeverityModerate,
			description: "Black rot is a fungal disease that affects grape vines, causing circular lesions on leaves and fruit mummification.",
			treatments: []string{
				"Remove and destroy infected plant material",
				"Apply fungicides preventatively",
				"Ensure good air circulation",
				"Practice proper vineyard sanitation",
			},
		},
		{
			plantType:   models.PlantTypeTomato,
			diseaseName: "Tomato Leaf Mold",
			confidence:  91.8,
			severity:    models.SeverityMild,
			description: "Leaf mold is a fungal disease that thrives in humid conditions, causing yellowing and browning of tomato leaves.",
			treatments: []string{
				"Improve ventilation in greenhouse",
				"Reduce humidity levels",
				"Remove affected leaves",
				"Apply appropriate fungicides",
			},
		},
	}

	// Randomly select a disease for demonstration
	rand.Seed(time.Now().UnixNano())
	randomDisease := mockDiseases[rand.Intn(len(mockDiseases))]

	result := &models.DiseaseResult{
		ID:          uuid.New().String(),
		ImageURI:    imageURI,
		PlantType:   randomDisease.plantType,
		DiseaseName: randomDisease.diseaseName,
		Confidence:  randomDisease.confidence,
		Severity:    randomDisease.severity,
		Description: randomDisease.description,
		Treatments:  randomDisease.treatments,
		Timestamp:   time.Now().UnixMilli(),
	}

	fmt.Printf("Mock analysis complete: %s - %s (%.1f%% confidence)\n",
		result.PlantType, result.DiseaseName, result.Confidence)

	return result, nil
}
