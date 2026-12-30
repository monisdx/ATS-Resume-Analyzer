package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"
)

var aiHTTPClient = &http.Client{Timeout: 60 * time.Second}

func CallAnalyzeResume(
	ctx context.Context,
	resumeHeader *multipart.FileHeader,
	jobDescription string,
) (map[string]any, error) {
	file, err := resumeHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open uploaded resume: %w", err)
	}
	defer file.Close()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("resume", resumeHeader.Filename)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare resume upload: %w", err)
	}
	if _, err := io.Copy(part, file); err != nil {
		return nil, fmt.Errorf("failed to read resume file: %w", err)
	}

	if err := writer.WriteField("job_description", jobDescription); err != nil {
		return nil, fmt.Errorf("failed to attach job description: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("failed to finalize request body: %w", err)
	}

	aiServiceURL := strings.TrimRight(os.Getenv("AI_SERVICE_URL"), "/")
	if aiServiceURL == "" {
		aiServiceURL = "http://localhost:8000"
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		aiServiceURL+"/api/v1/analyze-resume",
		&body,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create AI service request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := aiHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to reach AI service: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read AI service response: %w", err)
	}

	var aiResponse map[string]any
	if err := json.Unmarshal(respBytes, &aiResponse); err != nil {
		return nil, fmt.Errorf("invalid JSON returned from AI service: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("AI service error (%d): %v", resp.StatusCode, aiResponse["detail"])
	}

	return aiResponse, nil
}
