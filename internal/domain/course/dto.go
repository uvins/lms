package course

import "github.com/google/uuid"

type CreateCourseRequest struct {
	Name             string    `json:"name"`
	ShortDescription string    `json:"short_description"`
	FullDescription  string    `json:"full_description"`
	OrganisationName string    `json:"organisation_name"`
	LogoImageId      uuid.UUID `json:"logo_image_id"`
}
