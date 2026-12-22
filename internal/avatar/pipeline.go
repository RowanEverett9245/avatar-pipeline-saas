package avatar

import "fmt"

type AvatarInput struct {
	TenantID string
	UserID   string
	Filename string
	File     string
}

type AvatarResult struct {
	TenantID string
	UserID   string
	Image    string
}

type ImageAPI interface {
	Upload(string, string) (string, error)
	Crop(string, string) (string, error)
	Resize(string, int, int) (string, error)
	UpdateUser(string, string) error
}

func ProcessAvatar(api ImageAPI, in AvatarInput) (AvatarResult, error) {
	if in.TenantID == "" || in.UserID == "" || in.Filename == "" || in.File == "" {
		return AvatarResult{}, fmt.Errorf("tenant, user, filename, and file are required")
	}
	original, err := api.Upload(in.File, in.Filename)
	if err != nil {
		return AvatarResult{}, err
	}
	cropped, err := api.Crop(original, "1:1")
	if err != nil {
		return AvatarResult{}, err
	}
	processed, err := api.Resize(cropped, 256, 256)
	if err != nil {
		return AvatarResult{}, err
	}
	if err := api.UpdateUser(in.UserID, processed); err != nil {
		return AvatarResult{}, err
	}
	return AvatarResult{TenantID: in.TenantID, UserID: in.UserID, Image: processed}, nil
}
