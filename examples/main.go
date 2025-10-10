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

	resumes, err := client.GetResumeViewInfo(context.Background())
	if err != nil {
		fmt.Println("Error happened:", err)
		return
	}

	dictionary, _ := client.GetDictionaries(context.Background())
	fmt.Println("Resume:", resumes)
	fmt.Println()
	fmt.Println("Dictionary work format:", dictionary.WorkFormat)
	fmt.Println()
	fmt.Println("Dictionary resume search fields:", dictionary.ResumeSearchFields)
	fmt.Println()

	vacancies, err := client.GetVacancies(context.Background(), map[string]string{
		"work_format": "REMOTE",
		"text":        "Go OR Golang",
	})
	if err != nil {
		fmt.Println("Error happened:", err)
		return
	}

	fmt.Println("Vacancies", vacancies)
}
