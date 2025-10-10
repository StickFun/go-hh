package main

import (
	"context"
	"fmt"
	"go-hh"
)

func main() {
	accessToken := "Bearer YOUR_TOKEN_HERE"

	client := hh.NewClient(
		hh.WithAccessToken(accessToken),
		hh.WithUserAgent("Mozilla/5.0 (platform; rv:geckoversion) Gecko/geckotrail Firefox/firefoxversion"),
	)

	info, err := client.GetUserInfo(context.Background())
	if err != nil {
		fmt.Println("Error happened:", err)
		return
	}
	fmt.Println("User info:", info)

	resumes, err := client.GetResumeViewInfo(context.Background())
	if err != nil {
		fmt.Println("Error happened:", err)
		return
	}

	fmt.Println("Resumes info:", resumes)
}
