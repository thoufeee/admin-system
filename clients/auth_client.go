package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/thoufeee/admin-system/dto"
)

// auth  client model (rest)
type AuthClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewAuthClient(baseURL string) *AuthClient {
	return &AuthClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// pending response
type PendingTrainersResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		Trainers []dto.TrainerResponse `json:"trainers"`
		Total    int64                 `json:"total"`
		Limit    int                   `json:"limit"`
		Offset   int                   `json:"offset"`
	} `json:"data"`
}

// auth response
type authResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// list pending trainers
func (a *AuthClient) ListPendingTrainers(
	ctx context.Context,
	token string,
	limit int,
	offset int,
) (*PendingTrainersResponse, error) {

	query := url.Values{}
	query.Set("limit", strconv.Itoa(limit))
	query.Set("offset", strconv.Itoa(offset))

	endpoint := a.baseURL + "/internal/v1/trainers/pending?" + query.Encode()

	var result PendingTrainersResponse

	err := a.doRequest(ctx, http.MethodGet, endpoint, token, nil, &result)
	if err != nil {
		return nil, fmt.Errorf("failed to list pending trainers: %w", err)
	}

	return &result, nil
}

// approve trainers
func (a *AuthClient) ApproveTrainer(
	ctx context.Context,
	token string,
	trainerID string,
) error {

	endpoint := fmt.Sprintf(
		"%s/internal/v1/trainers/%s/approve",
		a.baseURL,
		url.PathEscape(trainerID),
	)

	var result authResponse

	if err := a.doRequest(
		ctx, http.MethodPatch, endpoint, token, nil, &result,
	); err != nil {
		return fmt.Errorf("failed to approve trainer: %w", err)
	}

	return nil
}

// reject trainers
func (a *AuthClient) RejectTrainer(
	ctx context.Context,
	token string,
	trainerID string,
) error {

	endpoint := fmt.Sprintf(
		"%s/internal/v1/trainers/%s/reject",
		a.baseURL,
		url.PathEscape(trainerID),
	)

	var result authResponse

	if err := a.doRequest(
		ctx, http.MethodPatch, endpoint, token, nil, &result,
	); err != nil {
		return fmt.Errorf("failed to reject trainer: %w", err)
	}

	return nil
}

// reusbale http request
func (a *AuthClient) doRequest(
	ctx context.Context,
	method string,
	endpoint string,
	token string,
	body any,
	result any,
) error {

	var requestBody io.Reader

	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request: %w", err)
		}

		requestBody = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		method,
		endpoint,
		requestBody,
	)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("auth service request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK ||
		resp.StatusCode >= http.StatusMultipleChoices {

		responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

		return fmt.Errorf(
			"auth service returned status %d: %s",
			resp.StatusCode,
			string(responseBody),
		)
	}

	if result == nil {
		return nil
	}

	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return fmt.Errorf("failed to decode auth response: %w", err)
	}

	return nil
}
