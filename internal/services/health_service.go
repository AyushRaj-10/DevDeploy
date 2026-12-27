package services

type HealthService struct{}

func NewHealthService() *HealthService {
    return &HealthService{}
}

func (s *HealthService) GetHealth() map[string]string {
    return map[string]string{
        "status":  "healthy",
        "message": "DevDeploy API is running",
    }
}