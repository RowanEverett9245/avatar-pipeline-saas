package main

import (
	"fmt"
	"log"
	"os"

	"avatar-pipeline-saas/internal/avatar"
)

func main() {
	client, err := avatar.NewClient(nil)
	if err != nil {
		log.Fatal(err)
	}
	tenantID := os.Getenv("AVATAR_TENANT_ID")
	userID := os.Getenv("AVATAR_USER_ID")
	if tenantID == "" || userID == "" {
		log.Fatal("AVATAR_TENANT_ID and AVATAR_USER_ID are required")
	}
	input := avatar.AvatarInput{TenantID: tenantID, UserID: userID, Filename: "avatar.png", File: os.Getenv("AVATAR_FILE_BASE64")}
	result, err := avatar.ProcessAvatar(client, input)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("tenant=%s user=%s avatar=%s\n", result.TenantID, result.UserID, result.Image)
}
