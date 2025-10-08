package main

import (
	"context"
	"fmt"
	"go-hh"
)

func main() {
	accessToken := "Bearer USERTSKDNLV40T1NB5BET44K4VGMP0ANRCBD8SA7QBLONKR5MM446QDL6OI1BKTO"

	client := hh.NewClient(
		hh.WithAccessToken(accessToken),
		hh.WithUserAgent("Mozilla/5.0 (platform; rv:geckoversion) Gecko/geckotrail Firefox/firefoxversion"),
	)

	info, err := client.GetResumeViewInfo(context.Background())
	if err != nil {
		fmt.Println("Error happened:", err)
		return
	}

	fmt.Println("Received user info:", info)

	vacancies, err := client.GetSimilarVacancies(context.Background(), info.Resumes[0].ID)
	if err != nil {
		fmt.Println("Error happened:", err)
	}

	fmt.Println("Received vacancies:", vacancies)

	appliedInfo, err := client.PostNegotiations(
		context.Background(),
		"Добрый день! Меня заинтересовала вакансия и я бы хотел попасть на собеседование.",
		info.Resumes[0].ID,
		vacancies.Vacancies[0].ID)

	if err != nil {
		fmt.Println("Error happened:", err)
		return
	}

	fmt.Println("Received dictionaries:", appliedInfo)
}
