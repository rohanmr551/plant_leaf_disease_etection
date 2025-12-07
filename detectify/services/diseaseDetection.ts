// Disease detection API service

import { DiseaseResult, AnalysisResponse } from '../types/disease';

// API Configuration
// For Android emulator: use 10.0.2.2
// For iOS simulator: use localhost
// For physical device: use your computer's IP address
const API_BASE_URL = 'http://10.0.2.2:3001'; // Change this based on your setup

/**
 * Disease detection service - connects to Go backend API
 */
export const DiseaseDetectionService = {
    /**
     * Analyze a plant image for disease detection
     * @param imageUri - Local URI of the image to analyze
     * @returns Promise with analysis results
     */
    async analyzePlantImage(imageUri: string): Promise<AnalysisResponse> {
        try {
            // Create FormData for multipart upload
            const formData = new FormData();

            // Extract filename from URI
            const filename = imageUri.split('/').pop() || 'plant.jpg';

            // Prepare the file for upload
            // React Native's FormData expects a specific format
            formData.append('image', {
                uri: imageUri,
                type: 'image/jpeg', // Adjust based on actual image type
                name: filename,
            } as any);

            console.log('Uploading image to backend:', API_BASE_URL + '/api/analyze');

            // Make API request
            const response = await fetch(`${API_BASE_URL}/api/analyze`, {
                method: 'POST',
                body: formData,
                headers: {
                    'Accept': 'application/json',
                    // Don't set Content-Type - let the browser/RN set it with boundary
                },
            });

            // Parse response
            const data = await response.json();

            if (!response.ok) {
                throw new Error(data.error || `HTTP error! status: ${response.status}`);
            }

            console.log('Analysis result:', data);

            return data as AnalysisResponse;
        } catch (error) {
            console.error('Error analyzing image:', error);
            return {
                success: false,
                error: error instanceof Error ? error.message : 'Failed to analyze image. Please check your connection.',
            };
        }
    },

    /**
     * Get disease information by name
     * This could be used for a disease encyclopedia feature
     */
    async getDiseaseInfo(diseaseName: string): Promise<any> {
        // Placeholder for future implementation
        return null;
    },

    /**
     * Check if the backend API is reachable
     */
    async checkHealth(): Promise<boolean> {
        try {
            const response = await fetch(`${API_BASE_URL}/health`, {
                method: 'GET',
                headers: {
                    'Accept': 'application/json',
                },
            });
            return response.ok;
        } catch (error) {
            console.error('Health check failed:', error);
            return false;
        }
    },
};
