package dto

type TrainerUserResponse struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
	Role  string `json:"role"`
}

// trainer response
type TrainerResponse struct {
	ID              string              `json:"id"`
	User            TrainerUserResponse `json:"user"`
	Bio             string              `json:"bio"`
	Specializations []string            `json:"specializations"`
	ExperienceYears int                 `json:"experience_years"`
	Certifications  []string            `json:"certifications"`
	HourlyRate      float64             `json:"hourly_rate"`
	ProfileImage    string              `json:"profile_image"`
	Status          string              `json:"status"`
	CreatedAt       string              `json:"created_at"`
}
