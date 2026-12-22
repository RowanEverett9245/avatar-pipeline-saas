package avatar

import (
	"testing"
)

type fakeAPI struct{ calls []string }

func (f *fakeAPI) Upload(file, filename string) (string, error) {
	f.calls = append(f.calls, "upload:"+filename)
	return "uploaded", nil
}
func (f *fakeAPI) Crop(image, aspect string) (string, error) {
	f.calls = append(f.calls, "crop:"+aspect)
	return "cropped", nil
}
func (f *fakeAPI) Resize(image string, width, height int) (string, error) {
	f.calls = append(f.calls, "resize")
	return "avatar.webp", nil
}
func (f *fakeAPI) UpdateUser(userID, avatar string) error {
	f.calls = append(f.calls, "user:"+userID+":"+avatar)
	return nil
}

func TestProcessAvatarWritesSquareAvatarToUser(t *testing.T) {
	tests := []struct {
		name  string
		input AvatarInput
		want  []string
	}{
		{"tenant onboarding", AvatarInput{TenantID: "acme", UserID: "u-7", Filename: "headshot.png", File: "base64-data"}, []string{"upload:headshot.png", "crop:1:1", "resize", "user:u-7:avatar.webp"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := &fakeAPI{}
			got, err := ProcessAvatar(api, tt.input)
			if err != nil {
				t.Fatal(err)
			}
			if got.Image != "avatar.webp" || got.TenantID != "acme" {
				t.Fatalf("unexpected result: %+v", got)
			}
			for i := range tt.want {
				if api.calls[i] != tt.want[i] {
					t.Fatalf("call %d: got %q want %q", i, api.calls[i], tt.want[i])
				}
			}
		})
	}
}
