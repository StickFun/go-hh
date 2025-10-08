package hh

import (
	"context"
	"encoding/json"
	"fmt"
	"go-hh/utils"
	"io"
	"net/http"
)

type Currency struct {
	Name         string `json:"name"`
	Abbreviation string `json:"abbr"`
	Code         string `json:"code"`
	Default      bool   `json:"default"`
	InUse        bool   `json:"in_use"`
}

type DictionaryValue struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Schedule struct {
	DictionaryValue
	UID string `json:"uid"`
}

type DictionariesResponse struct {
	AgeRestriction                 []DictionaryValue `json:"age_restriction"`
	ApplicantCommentAccessType     []DictionaryValue `json:"applicant_comment_access_type"`
	ApplicantCommentsOrder         []DictionaryValue `json:"applicant_comments_order"`
	ApplicantNegotiationStatus     []DictionaryValue `json:"applicant_negotiation_status"`
	BusinessTripReadiness          []DictionaryValue `json:"business_trip_readiness"`
	Currency                       []Currency        `json:"currency"`
	DriverLicenseTypes             []DictionaryValue `json:"driver_license_types"`
	EducationLevel                 []DictionaryValue `json:"education_level"`
	EmployerActiveVacanciesOrder   []DictionaryValue `json:"employer_active_vacancies_order"`
	EmployerArchivedVacanciesOrder []DictionaryValue `json:"employer_archived_vacancies_order"`
	EmployerHiddenVacanciesOrder   []DictionaryValue `json:"employer_hidden_vacancies_order"`
	EmployerRelation               []DictionaryValue `json:"employer_relation"`
	EmployerType                   []DictionaryValue `json:"employer_type"`
	Employment                     []DictionaryValue `json:"employment"`
	EmploymentForm                 []DictionaryValue `json:"employment_form"`
	Experience                     []DictionaryValue `json:"experience"`
	FlyInFlyOutDuration            []DictionaryValue `json:"fly_in_fly_out_duration"`
	Gender                         []DictionaryValue `json:"gender"`
	JobSearchStatusesApplicant     []DictionaryValue `json:"job_search_statuses_applicant"`
	JobSearchStatusesEmployer      []DictionaryValue `json:"job_search_statuses_employer"`
	LanguageLevel                  []DictionaryValue `json:"language_level"`
	MessagingStatus                []DictionaryValue `json:"messaging_status"`
	NegotiationsOrder              []DictionaryValue `json:"negotiations_order"`
	NegotiationsParticipantType    []DictionaryValue `json:"negotiations_participant_type"`
	NegotiationsState              []DictionaryValue `json:"negotiations_state"`
	PhoneCallStatus                []DictionaryValue `json:"phone_call_status"`
	PreferredContactType           []DictionaryValue `json:"preferred_contact_type"`
	RelocationType                 []DictionaryValue `json:"relocation_type"`
	ResumeAccessType               []DictionaryValue `json:"resume_access_type"`
	ResumeContactsSiteType         []DictionaryValue `json:"resume_contacts_site_type"`
	ResumeEmploymentForm           []DictionaryValue `json:"resume_employment_form"`
	ResumeHiddenFields             []DictionaryValue `json:"resume_hidden_fields"`
	ResumeModerationNote           []DictionaryValue `json:"resume_moderation_note"`
	ResumeSearchExperiencePeriod   []DictionaryValue `json:"resume_search_experience_period"`
	ResumeSearchFields             []DictionaryValue `json:"resume_search_fields"`
	ResumeSearchLabel              []DictionaryValue `json:"resume_search_label"`
	ResumeSearchLogic              []DictionaryValue `json:"resume_search_logic"`
	ResumeSearchOrder              []DictionaryValue `json:"resume_search_order"`
	ResumeSearchRelocation         []DictionaryValue `json:"resume_search_relocation"`
	ResumeStatus                   []DictionaryValue `json:"resume_status"`
	ResumeWorkFormat               []DictionaryValue `json:"resume_work_format"`
	Schedule                       []DictionaryValue `json:"schedule"`
	TravelTime                     []DictionaryValue `json:"travel_time"`
	VacancyBillingType             []DictionaryValue `json:"vacancy_billing_type"`
	VacancyCluster                 []DictionaryValue `json:"vacancy_cluster"`
	VacancyLabel                   []DictionaryValue `json:"vacancy_label"`
	VacancyNotProlongedReason      []DictionaryValue `json:"vacancy_not_prolonged_reason"`
	VacancyRelation                []DictionaryValue `json:"vacancy_relation"`
	VacancySearchFields            []DictionaryValue `json:"vacancy_search_fields"`
	VacancySearchOrder             []DictionaryValue `json:"vacancy_search_order"`
	VacancyType                    []DictionaryValue `json:"vacancy_type"`
	WorkFormat                     []DictionaryValue `json:"work_format"`
	WorkScheduleByDays             []DictionaryValue `json:"work_schedule_by_days"`
	WorkingDays                    []DictionaryValue `json:"working_days"`
	WorkingHours                   []DictionaryValue `json:"working_hours"`
	WorkingTimeIntervals           []DictionaryValue `json:"working_time_intervals"`
	WorkingTimeModes               []DictionaryValue `json:"working_time_modes"`
}

func (c *Client) GetDictionaries(ctx context.Context) (*DictionariesResponse, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, EndpointDictionaries, nil)
	if err != nil {
		return nil, err
	}

	if !utils.IsSuccessfulStatusCode(resp.StatusCode) {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("http error: status=%d body=%s",
			resp.StatusCode,
			string(errBody))
	}

	var dictionaries DictionariesResponse
	decodeErr := json.NewDecoder(resp.Body).Decode(&dictionaries)
	if decodeErr != nil {
		return nil, decodeErr
	}

	return &dictionaries, nil
}
