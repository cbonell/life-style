package service

type RecommendationService interface {
	GetRecommendations(userID string, limit int) ([]Recommendation, error)
}

type Recommendation struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	Title       string                 `json:"title"`
	Description string                 `json:"description,omitempty"`
	ImageURL    string                 `json:"image_url,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	Score       float64                `json:"score"`
}

type BasicRecommendationService struct{}

func NewBasicRecommendationService() *BasicRecommendationService {
	return &BasicRecommendationService{}
}

func (s *BasicRecommendationService) GetRecommendations(userID string, limit int) ([]Recommendation, error) {
	recommendations := []Recommendation{
		{
			ID:          "1",
			Type:        "music",
			Title:       "Discover Weekly Mix",
			Description: "Your personalized music recommendations",
			ImageURL:    "https://picsum.photos/200",
			Score:       0.95,
			Metadata: map[string]interface{}{
				"source": "spotify",
			},
		},
		{
			ID:          "2",
			Type:        "place",
			Title:       "Hidden Coffee Shop",
			Description: "A cozy spot in your neighborhood",
			ImageURL:    "https://picsum.photos/201",
			Score:       0.88,
		},
		{
			ID:          "3",
			Type:        "event",
			Title:       "Local Art Gallery Opening",
			Description: "Featuring emerging artists",
			ImageURL:    "https://picsum.photos/202",
			Score:       0.82,
		},
	}

	if limit > 0 && limit < len(recommendations) {
		return recommendations[:limit], nil
	}

	return recommendations, nil
}
